package plugin

import (
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/any"
	"github.com/golang/protobuf/ptypes/duration"
	"github.com/golang/protobuf/ptypes/empty"
	structpb "github.com/golang/protobuf/ptypes/struct"
	"github.com/golang/protobuf/ptypes/timestamp"
	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/jhump/protoreflect/desc"
)

var (
	// This handles the "well-known types" in protobuf that have custom JSON representations.
	//
	// https://developers.google.com/protocol-buffers/docs/proto3#json
	googleTypes = stringTypeList(map[proto.Message]string{
		&empty.Empty{}:          "{}",
		&timestamp.Timestamp{}:  "protobuf.timestamp",
		&duration.Duration{}:    "protobuf.duration",
		&wrappers.Int32Value{}:  "number",
		&wrappers.Int64Value{}:  "protobuf.int64",
		&wrappers.UInt32Value{}: "number",
		&wrappers.UInt64Value{}: "protobuf.uint64",
		&wrappers.FloatValue{}:  "number",
		&wrappers.DoubleValue{}: "number",
		&wrappers.StringValue{}: "string",
		&wrappers.BytesValue{}:  "string",
		&wrappers.BoolValue{}:   "boolean",
		&any.Any{}:              "object",
		&structpb.Struct{}:      "object",
		&structpb.Value{}:       "unknown",
		&structpb.ListValue{}:   "unknown[]",
	})
)

func stringTypeList(in map[proto.Message]string) map[string]string {
	ret := map[string]string{}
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
	_, ok := googleTypes[d.GetFullyQualifiedName()]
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
