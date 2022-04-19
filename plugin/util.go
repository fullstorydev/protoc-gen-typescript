package plugin

import (
	"strings"

	"github.com/jhump/protoreflect/desc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

var (
	// This handles the "well-known types" in protobuf that have custom JSON representations.
	//
	// https://developers.google.com/protocol-buffers/docs/proto3#json
	googleTypes = stringTypeList(map[proto.Message]string{
		&emptypb.Empty{}:          "{}",
		&timestamppb.Timestamp{}:  "protobuf.timestamp",
		&durationpb.Duration{}:    "protobuf.duration",
		&wrapperspb.Int32Value{}:  "number",
		&wrapperspb.Int64Value{}:  "protobuf.int64",
		&wrapperspb.UInt32Value{}: "number",
		&wrapperspb.UInt64Value{}: "protobuf.uint64",
		&wrapperspb.FloatValue{}:  "number",
		&wrapperspb.DoubleValue{}: "number",
		&wrapperspb.StringValue{}: "string",
		&wrapperspb.BytesValue{}:  "string",
		&wrapperspb.BoolValue{}:   "boolean",
		&anypb.Any{}:              "object",
		&structpb.Struct{}:        "object",
		&structpb.Value{}:         "unknown",
		&structpb.ListValue{}:     "unknown[]",
	})
)

func stringTypeList(in map[proto.Message]string) map[protoreflect.FullName]string {
	ret := map[protoreflect.FullName]string{}
	for k, v := range in {
		ret[proto.MessageName(k)] = v
	}
	if len(ret) != len(in) {
		panic("invalid map")
	}
	return ret
}

// Returns true if the target type is a well-known Google type we can generate code for.
func isTranslatableGoogleType(d desc.Descriptor) bool {
	_, ok := googleTypes[protoreflect.FullName(d.GetFullyQualifiedName())]
	return ok
}

func relative(fromPath string, toPath string) string {
	from := strings.Split(fromPath, "/")
	from = filterPathElements(from)
	to := strings.Split(toPath, "/")
	to = filterPathElements(to)

	// Remove common prefixes
	for len(from) > 0 && len(to) > 0 && from[0] == to[0] {
		from = from[1:]
		to = to[1:]
	}

	// For each remaining `from` element, prepend `../` to walk backwards
	for range from {
		to = append([]string{".."}, to...)
	}

	switch len(to) {
	case 0:
		return "."
	case 1:
		return "./" + to[0]
	default:
		return strings.Join(to, "/")
	}
}

// Remove any empty or '.' path elements.
func filterPathElements(in []string) []string {
	ret := make([]string, 0, len(in))
	for _, e := range in {
		if e != "" && e != "." {
			ret = append(ret, e)
		}
	}
	return ret
}
