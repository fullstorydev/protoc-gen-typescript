package plugin

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/jhump/protoreflect/desc"
)

type typeChecker struct {
	pkg         string
	fds         []*desc.FileDescriptor
	localDescs  map[desc.Descriptor]bool
	remoteDescs map[desc.Descriptor]bool
	stack       []desc.Descriptor
	errors      []error
}

func newTypeChecker(pkg string, fds []*desc.FileDescriptor) *typeChecker {
	return &typeChecker{
		pkg:         pkg,
		fds:         fds,
		localDescs:  map[desc.Descriptor]bool{},
		remoteDescs: map[desc.Descriptor]bool{},
	}
}

func (tc *typeChecker) collectTypes() {
	// Iteratively mark types as generable; this requires passes since the marks flow
	// "downhill" from Method -> In/Out type and Message -> Field types.
	for {
		lenBefore := len(tc.localDescs)
		for _, fd := range tc.fds {
			tc.collectFile(fd)
		}
		lenAfter := len(tc.localDescs)
		if lenBefore == lenAfter {
			break
		}
	}
}

func (tc *typeChecker) collectFile(fd *desc.FileDescriptor) {
	tc.push(fd)
	defer tc.pop(fd)

	for _, svc := range fd.GetServices() {
		tc.collectService(svc)
	}

	for _, msg := range fd.GetMessageTypes() {
		tc.collectMessage(msg, false)
	}

	for _, enm := range fd.GetEnumTypes() {
		tc.collectEnum(enm)
	}
}

func (tc *typeChecker) collectService(svc *desc.ServiceDescriptor) {
	if tc.localDescs[svc] || tc.remoteDescs[svc] {
		return
	}

	if myPkg := pkgFor(svc.GetFile()); myPkg != tc.pkg {
		panic("we should not be inspecting out-of-package services")
	}
	tc.localDescs[svc] = true

	tc.push(svc)
	defer tc.pop(svc)

	for _, meth := range svc.GetMethods() {
		tc.collectMethod(meth)
	}
}

func (tc *typeChecker) collectMethod(meth *desc.MethodDescriptor) {
	tc.push(meth)
	defer tc.pop(meth)

	if meth.IsClientStreaming() || meth.IsServerStreaming() {
		tc.addError(meth, "streams not yet supported")
		return
	}
	in := meth.GetInputType()
	out := meth.GetOutputType()
	tc.collectMessage(in, true)
	tc.collectMessage(out, true)
}

func (tc *typeChecker) collectMessage(msg *desc.MessageDescriptor, mustGen bool) {
	if tc.localDescs[msg] || tc.remoteDescs[msg] {
		return
	}

	if msg.IsMapEntry() {
		return
	}

	if myPkg := pkgFor(msg.GetFile()); myPkg != tc.pkg {
		if !mustGen {
			panic("we should only be inspecting out-of-package types if mustGen")
		}
		if isTranslatableGoogleType(msg) {
			return
		}
		tc.remoteDescs[msg] = true
		return
	}

	tc.localDescs[msg] = true
	tc.push(msg)
	defer tc.pop(msg)

	if parent, ok := msg.GetParent().(*desc.MessageDescriptor); ok {
		tc.collectMessage(parent, true)
	}

	for _, msg := range msg.GetNestedMessageTypes() {
		tc.collectMessage(msg, false)
	}

	for _, enm := range msg.GetNestedEnumTypes() {
		tc.collectEnum(enm)
	}

	for _, oneof := range msg.GetOneOfs() {
		tc.localDescs[oneof] = true
	}

	for _, f := range msg.GetFields() {
		tc.collectField(f)
	}
}

func (tc *typeChecker) collectField(fld *desc.FieldDescriptor) {
	tc.push(fld)
	defer tc.pop(fld)

	msg := fld.GetMessageType()
	enm := fld.GetEnumType()
	switch {
	case fld.IsMap():
		k, v := fld.GetMapKeyType(), fld.GetMapValueType()
		tc.collectField(k)
		tc.collectField(v)
	case msg != nil:
		tc.collectMessage(msg, true)
	case enm != nil:
		tc.collectEnum(enm)
	default:
		typ := fld.GetType()
		if typ >= 1 && typ <= 9 || typ >= 12 && typ <= 18 {
			// primitive type
		} else {
			tc.addError(fld, "i don't know what this is")
		}
	}
}

func (tc *typeChecker) collectEnum(enm *desc.EnumDescriptor) {
	if tc.localDescs[enm] || tc.remoteDescs[enm] {
		return
	}

	if myPkg := pkgFor(enm.GetFile()); myPkg != tc.pkg {
		if isTranslatableGoogleType(enm) {
			return
		}
		tc.remoteDescs[enm] = true
		return
	}

	tc.localDescs[enm] = true
}

func (tc *typeChecker) push(d desc.Descriptor) {
	tc.stack = append(tc.stack, d)
}

func (tc *typeChecker) pop(d desc.Descriptor) {
	if tc.stack[len(tc.stack)-1] != d {
		panic("wrong pop")
	}
	tc.stack = tc.stack[:len(tc.stack)-1]
}

func (tc *typeChecker) addError(d desc.Descriptor, msg string) {
	loc := func(d desc.Descriptor) string {
		line := 0
		if d.GetSourceInfo() != nil {
			line = int(d.GetSourceInfo().Span[0]) + 1
		}
		return fmt.Sprintf("%s:%d %s", d.GetFile().GetName(), line, d.GetName())
	}

	var buf bytes.Buffer
	_, _ = fmt.Fprintf(&buf, "%s: %s", loc(d), msg)

	// Skip the final FileDescriptor frame.
	for i := len(tc.stack) - 1; i > 0; i-- {
		_, _ = fmt.Fprintf(&buf, "\n...at %s", loc(tc.stack[i]))
	}

	tc.errors = append(tc.errors, errors.New(buf.String()))
}
