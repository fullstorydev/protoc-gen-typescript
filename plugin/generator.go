package plugin

import (
	"fmt"
	"sort"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/jhump/protoreflect/desc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

type generator struct {
	pkg     string
	fds     []*desc.FileDescriptor
	gen     map[desc.Descriptor]bool
	debug   bool
	outputs map[string]*output

	// track current processing
	fd      *desc.FileDescriptor
	output  *output
	parents map[string]*element
}

func newGenerator(pkg string, debug bool, fds []*desc.FileDescriptor, gen map[desc.Descriptor]bool) *generator {
	return &generator{
		pkg:     pkg,
		fds:     fds,
		gen:     gen,
		debug:   debug,
		outputs: map[string]*output{},
		parents: map[string]*element{},
	}
}

func (g *generator) dbgGen(d desc.Descriptor) {
	if g.debug {
		fmt.Println("gen: ", d.GetFullyQualifiedName())
	}
}

func (g *generator) generateTypes() {
	for _, fd := range g.fds {
		g.generateFile(fd)
	}
}

func (g *generator) generateFile(fd *desc.FileDescriptor) {
	if g.debug {
		fmt.Println(fd.GetFullyQualifiedName())
	}

	name := fileFor(fd)

	out := output{
		Name:      name,
		Pkg:       g.pkg,
		InputFile: fd.GetName(),
	}
	g.outputs[name] = &out
	g.output = &out
	g.fd = fd

	// Generate in original source code order.
	var toGen []desc.Descriptor
	for e := range g.gen {
		if e.GetFile() == fd {
			toGen = append(toGen, e)
		}
	}

	sort.Slice(toGen, func(i, j int) bool {
		pi := toGen[i].GetSourceInfo().GetSpan()
		pj := toGen[j].GetSourceInfo().GetSpan()
		if pi[0] != pj[0] {
			return pi[0] < pj[0]
		}
		return pi[1] < pj[1]
	})

	for _, d := range toGen {
		switch d := d.(type) {
		case *desc.ServiceDescriptor:
			g.generateService(d)
		case *desc.MessageDescriptor:
			g.generateMessage(d)
		case *desc.OneOfDescriptor:
			g.generateOneof(d)
		case *desc.EnumDescriptor:
			g.generateEnum(d)
		default:
			panic(d)
		}
	}

	out.Imports = mergeImports(out.Imports)
}

func (g *generator) generateService(svc *desc.ServiceDescriptor) {
	g.dbgGen(svc)

	svcElem := element{
		Kind:    Service,
		Name:    svc.GetName(),
		Comment: comments(svc, ""),
	}
	for _, meth := range svc.GetMethods() {
		m, ok := g.generateMethod(meth)
		if ok {
			svcElem.Methods = append(svcElem.Methods, m)
		}
	}

	g.output.AddElement(&svcElem)
}

func (g *generator) generateMethod(meth *desc.MethodDescriptor) (method, bool) {
	g.dbgGen(meth)
	if meth.IsClientStreaming() || meth.IsServerStreaming() {
		panic("streams not yet supported")
	}
	return method{
		Name:    meth.GetName(),
		Svc:     meth.GetService().GetFullyQualifiedName(),
		Comment: comments(meth, "  "),
		In:      g.makeTypeRef(meth.GetInputType()),
		Out:     g.makeTypeRef(meth.GetOutputType()),
	}, true
}

func (g *generator) generateMessage(msg *desc.MessageDescriptor) {
	g.dbgGen(msg)

	parent := getParentElementIfExists(msg, g.parents)
	indent := ""
	if parent != nil {
		indent = parent.Indent + "  "
	}
	var fields []field
	for _, f := range msg.GetFields() {
		fields = append(fields, g.generateField(f, indent+"  "))
	}
	e := element{
		Kind:     Message,
		Name:     msg.GetName(),
		Comment:  comments(msg, indent),
		Children: []*element{},
		Fields:   fields,
		Indent:   indent,
	}

	if parent != nil {
		parent.AddChild(&e)
	} else {
		g.output.AddElement(&e)
	}

	// Add to map so children can find this element
	g.parents[msg.GetFullyQualifiedName()] = &e
}

func (g *generator) generateField(fld *desc.FieldDescriptor, indent string) field {
	name := fld.GetJSONName()
	var typ string
	switch {
	case fld.IsMap():
		// all keys are strings on the wire, no matter what
		v := fld.GetMapValueType()
		typ = g.typeWithFullName(v)
		typ = fmt.Sprintf("{ [key: string]: %s }", typ)
	default:
		typ = g.typeWithFullName(fld)
		if fld.IsRepeated() {
			typ = typ + "[]"
		} else if fld.GetMessageType() != nil {
			typ = typ + " | null"
		}
		if fld.GetOneOf() != nil {
			name = name + "?"
		}
	}

	return field{
		Name:    name,
		Type:    typ,
		Comment: comments(fld, indent),
	}
}

func (g *generator) generateOneof(oneof *desc.OneOfDescriptor) {
	g.dbgGen(oneof)

	parent := getParentElementIfExists(oneof, g.parents) // guaranteed to exist for oneof
	indent := parent.Indent + "  "

	var values []value
	types := map[string]bool{}
	for _, f := range oneof.GetChoices() {
		values = append(values, value{f.GetJSONName(), comments(f, indent+"  "), f.GetNumber()})
		types[g.typeWithFullName(f)] = true
	}
	var typeList []string
	for k := range types {
		typeList = append(typeList, k)
	}
	sort.Strings(typeList)
	typeList = append(typeList, "null")

	e := element{
		Kind:      Oneof,
		Name:      oneof.GetName(),
		Comment:   comments(oneof, indent),
		Parent:    parent,
		GenKeys:   false, // TODO(scottb): should this be a protoc option?
		Indent:    indent,
		Values:    values,
		UnionType: strings.Join(typeList, " | "),
	}

	parent.AddChild(&e)
}

func (g *generator) generateEnum(enm *desc.EnumDescriptor) {
	g.dbgGen(enm)

	parent := getParentElementIfExists(enm, g.parents)
	indent := ""
	if parent != nil {
		indent = parent.Indent + "  "
	}
	var values []value
	for _, en := range enm.GetValues() {
		values = append(values, value{
			Name:    en.GetName(),
			Value:   en.GetNumber(),
			Comment: comments(en, indent+"  "),
		})
	}
	e := element{
		Kind:    Enum,
		Name:    enm.GetName(),
		Comment: comments(enm, indent),
		Values:  values,
		Indent:  indent,
	}

	if parent != nil {
		parent.AddChild(&e)
	} else {
		g.output.AddElement(&e)
	}
}

// typeWithFullName will prepend the appropriate package name and enclosing messages (parents) to generate
// the unique identifier to a type
func (g *generator) typeWithFullName(fld *desc.FieldDescriptor) string {
	helper := func(fld desc.Descriptor, typ string, fd *desc.FileDescriptor) string {
		// First, trim the type so we can squish the ancestry name in between it and the package name
		importedPackageName := ""
		if fld.GetFile() != fd {
			packageName := fld.GetFile().GetPackage()
			if len(packageName) < len(typ) && packageName == typ[:len(packageName)] {
				importedPackageName = makePackageNameValid(packageName) + "."
				typ = typ[len(importedPackageName):]
			}
		}

		// Add the fully qualified name
		fldParent := fld.GetParent()
		if _, ok := fldParent.(*desc.MessageDescriptor); ok {
			fieldAncestryName := getFullNameWithoutPackage(fldParent)
			typ = fieldAncestryName + "." + typ
		}

		return importedPackageName + typ
	}

	typ := g.baseType(fld)
	if fld.GetEnumType() != nil {
		return helper(fld.GetEnumType(), typ, g.fd)
	}
	if fld.GetMessageType() != nil {
		return helper(fld.GetMessageType(), typ, g.fd)
	}

	return typ
}

func (g *generator) baseType(fld *desc.FieldDescriptor) string {
	switch fld.GetType() {
	case descriptorpb.FieldDescriptorProto_TYPE_DOUBLE:
		return "number"
	case descriptorpb.FieldDescriptorProto_TYPE_FLOAT:
		return "number"
	case descriptorpb.FieldDescriptorProto_TYPE_INT64:
		g.output.ImportAs("protobuf", "@fullstorydev/protobuf/google/protobuf")
		return "protobuf.int64"
	case descriptorpb.FieldDescriptorProto_TYPE_UINT64:
		g.output.ImportAs("protobuf", "@fullstorydev/protobuf/google/protobuf")
		return "protobuf.uint64"
	case descriptorpb.FieldDescriptorProto_TYPE_INT32:
		return "number"
	case descriptorpb.FieldDescriptorProto_TYPE_FIXED64:
		g.output.ImportAs("protobuf", "@fullstorydev/protobuf/google/protobuf")
		return "protobuf.uint64"
	case descriptorpb.FieldDescriptorProto_TYPE_FIXED32:
		return "number"
	case descriptorpb.FieldDescriptorProto_TYPE_BOOL:
		return "boolean"
	case descriptorpb.FieldDescriptorProto_TYPE_STRING:
		return "string"
	case descriptorpb.FieldDescriptorProto_TYPE_MESSAGE:
		return g.makeTypeRef(fld.GetMessageType())
	case descriptorpb.FieldDescriptorProto_TYPE_BYTES:
		return "string"
	case descriptorpb.FieldDescriptorProto_TYPE_UINT32:
		return "number"
	case descriptorpb.FieldDescriptorProto_TYPE_ENUM:
		return g.makeTypeRef(fld.GetEnumType())
	case descriptorpb.FieldDescriptorProto_TYPE_SFIXED32:
		return "number"
	case descriptorpb.FieldDescriptorProto_TYPE_SFIXED64:
		g.output.ImportAs("protobuf", "@fullstorydev/protobuf/google/protobuf")
		return "protobuf.int64"
	case descriptorpb.FieldDescriptorProto_TYPE_SINT32:
		return "number"
	case descriptorpb.FieldDescriptorProto_TYPE_SINT64:
		g.output.ImportAs("protobuf", "@fullstorydev/protobuf/google/protobuf")
		return "protobuf.int64"
	default:
		panic("Unknown type: " + fld.GetType().String())
	}
}

func (g *generator) makeTypeRef(d desc.Descriptor) string {
	if t, ok := googleTypes[protoreflect.FullName(d.GetFullyQualifiedName())]; ok {
		if strings.HasPrefix(t, "protobuf.") {
			g.output.ImportAs("protobuf", "@fullstorydev/protobuf/google/protobuf")
		}
		return t
	}

	// Same file, use the simple name.
	if g.fd == d.GetFile() {
		return d.GetName()
	}

	// Same package, use the simple name, but add an import.
	pkg := pkgFor(d.GetFile())
	if g.pkg == pkg {
		g.output.ImportType(d.GetName(), d.GetFile().GetName())
		return d.GetName()
	}

	// Cross package, use the package qualified simple name, and add an import.
	g.output.ImportAs(makePackageNameValid(d.GetFile().GetPackage()), pkg)
	return fmt.Sprintf("%s.%s", d.GetFile().GetPackage(), d.GetName())
}

func comments(d desc.Descriptor, indent string) string {
	var allComments string
	if si := d.GetSourceInfo(); si != nil {
		allComments = si.GetLeadingComments() + si.GetTrailingComments()
	}
	var parts []string
	if allComments != "" {
		parts = strings.Split(allComments, "\n")
		if parts[len(parts)-1] == "" {
			parts = parts[:len(parts)-1]
		}
	}

	if d.GetOptions() != nil {
		mr := proto.MessageReflect(d.GetOptions())
		deprecatedField := mr.Descriptor().Fields().ByName("deprecated")
		if deprecatedField != nil && mr.Get(deprecatedField).Bool() {
			if len(parts) == 0 {
				// no other comments
				parts = []string{" @deprecated"}
			} else {
				// append to existing comments
				parts = append(parts, "", " @deprecated")
			}
		}
	}

	if len(parts) == 0 {
		return ""
	}

	if len(parts) == 1 {
		return indent + "/**" + parts[0] + " */\n"
	}

	ret := indent + "/**\n"
	for _, p := range parts {
		ret += indent + " *" + p + "\n"
	}
	ret += indent + " */\n"
	return ret
}

// Return the parent MessageDescriptor, to be used to track where to add namespaces in the output
func getParentElementIfExists(d desc.Descriptor, parents map[string]*element) *element {
	parentDescriptor := d.GetParent()
	if _, ok := parentDescriptor.(*desc.MessageDescriptor); ok {
		fullAncestryName := parentDescriptor.GetFullyQualifiedName()
		return parents[fullAncestryName]
	}

	return nil
}

func getFullNameWithoutPackage(d desc.Descriptor) string {
	name := d.GetFullyQualifiedName()
	packageName := d.GetFile().GetPackage()
	return name[len(packageName)+1:]
}

// Replace package names that have "." with "_" so it's compatible with typescript
func makePackageNameValid(file string) string {
	return strings.ReplaceAll(file, ".", "_")
}
