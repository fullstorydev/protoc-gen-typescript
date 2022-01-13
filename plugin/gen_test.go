package plugin

import (
	"io"
	"io/ioutil"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golang/protobuf/jsonpb"
	"github.com/google/go-cmp/cmp"
	"github.com/jhump/goprotoc/plugins"
	"github.com/jhump/protoreflect/desc"
	"github.com/jhump/protoreflect/desc/protoparse"
	"github.com/jhump/protoreflect/dynamic"
	"gotest.tools/v3/assert"
)

var (
	parser = protoparse.Parser{
		ImportPaths:           []string{"testdata/"},
		IncludeSourceCodeInfo: true,
	}
)

func parse(t *testing.T) []*desc.FileDescriptor {
	fds, err := parser.ParseFiles("gen_test.proto")
	assert.NilError(t, err)
	return fds
}

func TestGenerate(t *testing.T) {
	fds := parse(t)
	req := &plugins.CodeGenRequest{Files: fds}
	rsp := plugins.NewCodeGenResponse("", nil)
	err := DoCodeGen(req, rsp)
	assert.NilError(t, err)

	got := 0
	err = rsp.ForEach(func(name, insertionPoint string, data io.Reader) error {
		got++
		t.Log(name)
		out, err := ioutil.ReadAll(data)
		assert.NilError(t, err)

		// Make sure it matches on-disk expected output
		file := filepath.Join("../ts/", name)
		expect, err := ioutil.ReadFile(file)
		assert.NilError(t, err, "failed to read: %s", name)

		if !assert.Check(t, cmp.Equal(expect, out)) {
			// Conveniently write the correct ouput...
			_ = ioutil.WriteFile(file, out, 0666)
		}
		return nil
	})
	assert.NilError(t, err)
	assert.Equal(t, 2, got, "wrong number of output files")
}

// This test helps us ensure that our Typescript types are correct, we can try out various Go JSON serializations
// and verify they make sense for the Typescript def.
func TestMarshal(t *testing.T) {
	fds := parse(t)
	assert.Equal(t, 1, len(fds), "wrong")
	md := fds[0].FindMessage("fullstory.protoc_gen_typescript.plugin.testdata.Protobuf")
	assert.Assert(t, md != nil)

	// Slightly tweak our default marshaller to not emit defaults for these match tests.
	m := jsonpb.Marshaler{EnumsAsInts: true, EmitDefaults: false}
	u := jsonpb.Unmarshaler{}

	tcs := []struct {
		in, expect string
	}{
		{`{}`, `{}`},
		{`{ "foo": 0 }`, `{}`},                        // 0 values don't survive round trip
		{`{ "ooi32": 0 }`, `{"ooi32":0}`},             // unless they are part of a oneof
		{`{ "ooPrimitive": 0 }`, `{"ooPrimitive":0}`}, // unless they are part of a oneof
		{`{ "ooi32": 1, "oou32": 2 }`, `{"oou32":2}`}, // last oneof wins
		{`{ "oou32": 2, "ooi32": 1 }`, `{"ooi32":1}`}, // last oneof wins
	}
	for _, tc := range tcs {
		p := dynamic.NewMessage(md)
		err := u.Unmarshal(strings.NewReader(tc.in), p)
		assert.NilError(t, err)
		var out strings.Builder
		err = m.Marshal(&out, p)
		assert.NilError(t, err)
		t.Log(out.String())
		assert.Equal(t, tc.expect, out.String(), "wrong")
	}

	// Test empty output with emit defaults (normal).
	m.EmitDefaults = true
	m.Indent = "  "
	var out strings.Builder
	err := m.Marshal(&out, dynamic.NewMessage(md))
	assert.NilError(t, err)
	t.Log(out.String())
	assert.Equal(t, emptyMsg, out.String(), "wrong")
}

const emptyMsg = `{
  "foo": 0,
  "name": "",
  "date": null,
  "obj": null,
  "bytes": null,
  "strVal": null,
  "i32": 0,
  "i64": "0",
  "u32": 0,
  "u64": "0",
  "i32Array": [
    
  ],
  "i64Array": [
    
  ],
  "u32Array": [
    
  ],
  "u64Array": [
    
  ],
  "i32ToStringMap": {
    
  },
  "i64ToStringMap": {
    
  },
  "u32ToStringMap": {
    
  },
  "u64ToStringMap": {
    
  },
  "stringToI32Map": {
    
  },
  "stringToI64Map": {
    
  },
  "stringToU32Map": {
    
  },
  "stringToU64Map": {
    
  },
  "list": null,
  "val": null,
  "any": null,
  "messageArray": [
    
  ],
  "who": "",
  "dur": null,
  "boo": null,
  "si32": 0,
  "si64": "0",
  "f32": 0,
  "f64": "0",
  "sf32": 0,
  "sf64": "0"
}`
