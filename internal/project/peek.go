package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/polarity-dev/mestiere/internal/fsx"
	"github.com/polarity-dev/mestiere/internal/manifest"
	"github.com/polarity-dev/mestiere/internal/naming"
	"github.com/polarity-dev/mestiere/internal/registry"
)

// PeekSource is the registry a peek reads a skill from.
type PeekSource struct {
	p   *Project
	reg *manifest.Registry
	// Configured reports whether this project or the global manifest lists the
	// registry, by name or by URL.
	Configured bool
}

// URL is the registry's git URL as given or configured.
func (s *PeekSource) URL() string { return s.reg.URL }

// Peeked is a skill written to the cache, outside every skills folder, so an
// agent can read it for one conversation without installing it.
type Peeked struct {
	Registry string
	URL      string
	Commit   string
	Spec     naming.Spec
	Dir      string
	Files    []string
}

// FindPeekSource resolves target, a registry name or a git URL, against this
// project's registries and then the global ones. A URL that neither lists is
// returned unconfigured, for the caller to confirm. A non-empty ref overrides
// the configured one.
func FindPeekSource(dir, target, ref string) (*PeekSource, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	var scopes []*Project
	if p, err := Open(dir); err == nil {
		scopes = append(scopes, p)
	} else if !errors.Is(err, manifest.ErrNotFound) {
		return nil, err
	}
	g, err := OpenGlobal()
	if err != nil {
		return nil, err
	}
	scopes = append(scopes, g)

	isName := registryNameRe.MatchString(target)
	url := target
	if !isName && isLocalPath(target) && !filepath.IsAbs(target) {
		abs, err := filepath.Abs(filepath.Join(dir, target))
		if err != nil {
			return nil, err
		}
		url = abs
	}
	for _, p := range scopes {
		for _, reg := range p.Manifest.Registries {
			if reg.Name == target || (!isName && sameRepo(p.resolveURL(reg.URL), url)) {
				reg = reg.Clone()
				if ref != "" {
					reg.Ref = ref
				}
				return &PeekSource{p: p, reg: reg, Configured: true}, nil
			}
		}
	}
	if isName {
		return nil, fmt.Errorf("unknown registry %q; name a configured registry, or give a git URL or a path starting with ./", target)
	}
	p := newProject(dir, manifest.New(filepath.Join(dir, manifest.FileName)))
	return &PeekSource{p: p, reg: &manifest.Registry{Name: url, URL: url, Ref: ref}}, nil
}

// Peek writes the skill raw names to the cache and returns where it is. The
// folder is named after the skill's content, so peeking again reuses it.
func (s *PeekSource) Peek(raw string) (*Peeked, error) {
	p, reg := s.p, s.reg
	if !s.Configured {
		if err := p.detectLayout(reg); err != nil {
			return nil, err
		}
	}
	m, commit, err := p.fetchRef(reg)
	if err != nil {
		return nil, err
	}
	catalog, err := catalogAt(reg, m, commit)
	if err != nil {
		return nil, err
	}
	spec, err := peekSpec(reg, catalog, raw)
	if err != nil {
		return nil, err
	}
	content, err := m.MaterializeAt(commit, spec, spec.PathIn(reg.Root()))
	if err != nil {
		return nil, err
	}
	root, err := registry.PeekRoot()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, spec.InstalledName()+"-"+content.Tree[:12])
	// A reused folder must still hold the published content: the agent may have edited it.
	if tree, err := fsx.TreeHash(dir, m.ObjectFormat()); err != nil || tree != content.Tree {
		if err := os.MkdirAll(root, 0o755); err != nil {
			return nil, err
		}
		staged, err := fsx.TempSibling(dir)
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(staged)
		if err := m.WriteContent(content, staged); err != nil {
			return nil, err
		}
		if err := fsx.ReplaceDir(staged, dir); err != nil {
			return nil, err
		}
	}
	pk := &Peeked{Registry: reg.Name, URL: reg.URL, Commit: commit, Spec: spec, Dir: dir}
	for _, e := range content.Entries {
		pk.Files = append(pk.Files, e.Path)
	}
	return pk, nil
}

// peekSpec finds the one skill raw names in catalog.
func peekSpec(reg *manifest.Registry, catalog map[string][]string, raw string) (naming.Spec, error) {
	if reg.Flat() {
		spec, err := naming.ParsePlain(raw)
		if err != nil {
			return spec, err
		}
		if !contains(catalog[""], spec.Skill) {
			return spec, fmt.Errorf("registry %s has no skill %s%s", reg.Name, spec, didYouMean(spec.Skill, catalog[""]))
		}
		return spec, nil
	}
	offered := func(c naming.Spec) bool {
		_, hasNS := catalog[c.Namespace]
		return hasNS && (c.IsNamespace() || contains(catalog[c.Namespace], c.Skill))
	}
	var names []string
	for ns, skills := range catalog {
		for _, s := range skills {
			names = append(names, ns+"/"+s)
		}
	}
	suggest := func(s string) string { return didYouMean(s, names) }
	spec, err := pickSpec(raw, "in registry "+reg.Name, offered)
	if errors.Is(err, errNoMatch) {
		return spec, fmt.Errorf("%w%s", err, suggest(raw))
	}
	if err != nil {
		return spec, err
	}
	if spec.IsNamespace() {
		return spec, fmt.Errorf("%s is a namespace; peek one skill, such as %s/<skill>", spec.Namespace, spec.Namespace)
	}
	return offeredSkill(spec, reg.Name, offered, suggest)
}

// isLocalPath reports whether a registry URL is a path on this machine.
func isLocalPath(url string) bool { return !strings.Contains(url, "://") && !isSCP(url) }

// isSCP reports whether url has git's scp-like form, such as git@host:org/repo.
func isSCP(url string) bool {
	colon := strings.Index(url, ":")
	return colon > 0 && !strings.Contains(url[:colon], "/")
}

// sameRepo reports whether two registry URLs name the same repository, so
// https and ssh forms of one remote, with or without .git, match.
func sameRepo(a, b string) bool { return repoKey(a) == repoKey(b) }

func repoKey(url string) string {
	url = strings.TrimSpace(url)
	switch {
	case strings.Contains(url, "://"):
		url = url[strings.Index(url, "://")+3:]
	case isSCP(url):
		url = strings.Replace(url, ":", "/", 1)
	default:
		return strings.TrimSuffix(filepath.Clean(url), ".git")
	}
	if at := strings.Index(url, "@"); at >= 0 && !strings.Contains(url[:at], "/") {
		url = url[at+1:]
	}
	return strings.ToLower(strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git"))
}
