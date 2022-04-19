package plugin

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/reflect/protoreflect"
	"gotest.tools/v3/assert"
)

func TestRelative(t *testing.T) {
	tcs := []struct {
		from, to, want string
	}{
		{"", "", "."},
		{"", "github.com/fullstorydev/emulators", "github.com/fullstorydev/emulators"},
		{"github.com/fullstorydev/emulators", "github.com/fullstorydev/emulators", "."},
		{"github.com/fullstorydev/emulators", "github.com/fullstorydev/emulators/emulators.proto", "./emulators.proto"},
		{"github.com/fullstorydev/emulators", "github.com/fullstorydev/gosolr", "../gosolr"},
		{"github.com/fullstorydev/emulators", "github.com/fullstorydev/go/eventstream", "../go/eventstream"},
		{"github.com/fullstorydev/emulators", "", "../../.."},
	}
	for _, tc := range tcs {
		got := relative(tc.from, tc.to)
		assert.Check(t, cmp.Equal(tc.want, got), "%s != %s", tc.want, got)
	}
}

func TestMaps(t *testing.T) {
	expect := map[protoreflect.FullName]string{
		"google.protobuf.Empty":       "{}",
		"google.protobuf.Timestamp":   "protobuf.timestamp",
		"google.protobuf.Duration":    "protobuf.duration",
		"google.protobuf.Int32Value":  "number",
		"google.protobuf.Int64Value":  "protobuf.int64",
		"google.protobuf.UInt32Value": "number",
		"google.protobuf.UInt64Value": "protobuf.uint64",
		"google.protobuf.FloatValue":  "number",
		"google.protobuf.DoubleValue": "number",
		"google.protobuf.StringValue": "string",
		"google.protobuf.BytesValue":  "string",
		"google.protobuf.BoolValue":   "boolean",
		"google.protobuf.Any":         "object",
		"google.protobuf.Struct":      "object",
		"google.protobuf.Value":       "unknown",
		"google.protobuf.ListValue":   "unknown[]",
	}
	assert.DeepEqual(t, expect, googleTypes)
}
