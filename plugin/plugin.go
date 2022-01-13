// Package plugin implements a protoc plugin that generates typescript
// message and client stubs that use grpc-over-http as json.
package plugin

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jhump/goprotoc/plugins"
	"github.com/jhump/protoreflect/desc"
)

func DoCodeGen(req *plugins.CodeGenRequest, resp *plugins.CodeGenResponse) error {
	args, err := parseArgs(req.Args)
	if err != nil {
		return err
	}

	if len(req.Files) == 0 {
		return nil
	}

	//names = plugins.GoNames{ImportMap: args.importMap}
	//if args.importPath != "" {
	//	// if we're overriding import path, go ahead and query
	//	// package for each file, which will cache the override name
	//	// so all subsequent queries are consistent
	//	for _, fd := range req.Files {
	//		// Only use the override for files that don't otherwise have an
	//		// entry in the specified import map
	//		if _, ok := args.importMap[fd.GetName()]; !ok {
	//			names.GoPackageForFileWithOverride(fd, args.importPath)
	//		}
	//	}
	//}

	var pkg string
	for i, fd := range req.Files {
		myPkg := pkgFor(fd)
		if i == 0 {
			pkg = myPkg
		} else if pkg != myPkg {
			return fmt.Errorf("%s != %s; typescript generation must be package-at-a-time", pkg, myPkg)
		}

	}

	tc := newTypeChecker(pkg, req.Files)
	tc.collectTypes()

	for _, err := range tc.errors {
		_, _ = fmt.Fprintln(os.Stderr, err)
	}
	if len(tc.errors) > 0 {
		return errors.New("encountered errors")
	}

	gen := newGenerator(pkg, args.debug, req.Files, tc.localDescs)
	gen.generateTypes()

	// Generate each file.
	var indexPaths []string
	for _, o := range gen.outputs {
		if len(o.Elements) > 0 {
			w := resp.OutputFile(o.Name)
			if err := tmpl.Execute(w, o); err != nil {
				panic(err)
			}
			indexPaths = append(indexPaths, "./"+o.InputFile)
		}
	}

	// Generate the index.
	if len(indexPaths) > 0 {
		sort.Strings(indexPaths)
		w := resp.OutputFile(pkg + "/" + "index.ts")
		if err := indexTmpl.Execute(w, indexPaths); err != nil {
			panic(err)
		}
	}

	return nil
}

type codeGenArgs struct {
	debug bool
	//importPath string
	//importMap  map[string]string
}

func parseArgs(args []string) (codeGenArgs, error) {
	var result codeGenArgs
	for _, arg := range args {
		vals := strings.SplitN(arg, "=", 2)
		switch vals[0] {
		case "debug":
			if len(vals) == 1 {
				// if no value, assume "true"
				result.debug = true
				break
			}
			switch strings.ToLower(vals[1]) {
			case "true", "on", "yes", "1":
				result.debug = true
			case "false", "off", "no", "0":
				result.debug = false
			default:
				return result, fmt.Errorf("invalid boolean arg for option 'debug': %s", vals[1])
			}

		case "import_path":
			if len(vals) == 1 {
				return result, fmt.Errorf("plugin option 'import_path' requires an argument")
			}
			//result.importPath = vals[1]

		default:
			//if len(vals[0]) > 1 && vals[0][0] == 'M' {
			//	if len(vals) == 1 {
			//		return result, fmt.Errorf("plugin 'M' options require an argument: %s", vals[0])
			//	}
			//	if result.importMap == nil {
			//		result.importMap = map[string]string{}
			//	}
			//	result.importMap[vals[0][1:]] = vals[1]
			//	break
			//}

			return result, fmt.Errorf("unknown plugin option: %s", vals[0])
		}
	}
	return result, nil
}

func pkgFor(fd *desc.FileDescriptor) string {
	return strings.ReplaceAll(fd.GetPackage(), ".", "/")
}

func fileFor(fd *desc.FileDescriptor) string {
	return pkgFor(fd) + "/" + filepath.Base(fd.GetName()) + ".ts"
}
