package plugin

import (
	"sort"
	"strings"
)

type output struct {
	Name      string
	InputFile string
	Pkg       string
	Imports   []importSpec
	Elements  []*element
}

func (o *output) ImportType(typ string, path string) {
	path = relative(o.Pkg, path)
	o.Imports = append(o.Imports, importSpec{
		TypeList: typelist{},
		Path:     path,
	})
}

func (o *output) ImportAs(as string, path string) {
	if !strings.HasPrefix(path, "@") {
		path = relative(o.Pkg, path)
	}
	o.Imports = append(o.Imports, importSpec{
		As:   as,
		Path: path,
	})
}

func (o *output) AddElement(e *element) {
	o.Elements = append(o.Elements, e)
}

type typelist map[string]struct{}

func (tl typelist) String() string {
	var types []string
	for k := range tl {
		types = append(types, k)
	}
	sort.Strings(types)
	return strings.Join(types, ", ")
}

type importSpec struct {
	TypeList typelist
	As       string
	Path     string
}

type kind string

const (
	Service = kind("service")
	Message = kind("message")
	Oneof   = kind("oneof")
	Enum    = kind("enum")
)

type element struct {
	Kind    kind
	Name    string
	Comment string

	// Service
	Methods []method

	// Used by all except Service
	Indent string

	// Message
	Fields   []field
	Children []*element // We want to generate definitions of Children under this element namespace

	// Enum, Oneof
	Values []value

	// Oneof
	UnionType string
	GenKeys   bool
	Parent    *element
}

func (e *element) AddChild(child *element) {
	e.Children = append(e.Children, child)
}

type method struct {
	Name    string
	Comment string
	Svc     string
	In, Out string
}

type field struct {
	Name    string
	Comment string
	Type    string
}

type value struct {
	Name    string
	Comment string
	Value   int32
}

func mergeImports(in []importSpec) []importSpec {
	if len(in) == 0 {
		return nil
	}

	// Sort.
	sort.Slice(in, func(i, j int) bool {
		a := in[i]
		b := in[j]
		if a.As != b.As {
			return a.As < b.As
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return false
	})

	// Merge.
	wIdx := 0
	for _, spec := range in {
		if wIdx > 0 {
			last := &in[wIdx-1]
			if last.Path == spec.Path && last.As == spec.As {
				for k := range spec.TypeList {
					last.TypeList[k] = struct{}{}
				}
				continue // drop duplicates
			}
		}
		in[wIdx] = spec
		wIdx++
	}
	return in[:wIdx]
}
