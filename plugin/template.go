package plugin

import "text/template"

// TODO(scottb): const enums!

const (
	tmplText =
	// Define a template to create nested definitions which are surrounded by a namespace. This template calls itself recursively
	`{{define "Namespace"}}{{$indent := .Indent}}
` +
		// enum
		`{{- if eq .Kind "enum" -}}
{{.Comment}}{{$indent}}export enum {{.Name}} {
{{range $i, $e := .Values}}{{if $i}},
{{end}}{{- .Comment}}
{{- $indent}}  {{.Name}} = {{.Value}}{{end}}
{{$indent}}}
` +
		// message/interface
		`{{- else if eq .Kind "message" -}}
{{.Comment}}{{$indent}}export interface {{.Name}} {
{{- range .Fields}}
{{.Comment}}
{{- $indent}}  {{.Name}}: {{.Type}};{{end}}
{{$indent}}}
` +
		// oneof
		`{{- else if eq .Kind "oneof" -}}{{with $o := . -}}
{{.Comment}}{{$indent}}export enum {{.Name}} {
{{- range $i, $e := .Values}}{{if $i}},{{end}}
{{.Comment}}{{$indent}}  {{.Name}} = {{.Value}}{{end}}
{{$indent}}}
{{- if .GenKeys }}

{{.Comment -}}
{{$indent}}/** Deprecated: use numeric constants instead of strings. */
{{$indent}}export enum {{.Name}}_keys { {{- range $i, $e := .Values}}{{if $i}},{{end}}
{{.Comment}}{{$indent}}  {{.Name}} = '{{.Name}}'{{end}}
{{$indent}}}
{{- end}}

{{.Comment}}{{$indent}}export function {{.Name}}_oneof(m: {{.Parent.Name}}): [{{.Name}}, {{.UnionType}}] {
{{- range .Values}}
{{$indent}}  if (m.{{.Name}} != null) { return [{{$o.Name}}.{{.Name}}, m.{{.Name}}] }{{end}}
{{$indent}}  return [0, null];
{{$indent}}}
{{- end}}
{{- end -}}
` +
		// If there are children, enclose them in a namespace and call this template recursively on each of them
		`{{- if .Children}}

{{.Comment}}{{$indent}}export namespace {{.Name}} {
{{- range $i, $e := .Children}}{{if $i}}{{"\n"}}{{end}}
{{template "Namespace" $e}}{{end}}
{{$indent}}}
{{- end -}}
{{- end -}}
` +
		// Start of the file. Header and imports
		`// DO NOT EDIT -- generated from {{.InputFile}}
{{if .Imports}}
{{range .Imports -}}
import
{{- if .As}} * as {{.As -}}
{{else}} { {{.TypeList}} }
{{- end}} from '{{.Path}}';
{{end}}{{end -}}
` +
		// Services. These will never be nested, but all other types are called and generated through
		// the nested template
		`{{range $i, $e := .Elements}}
{{if eq .Kind "service" -}}
{{.Comment}}export namespace {{.Name}} {
{{range .Methods}}
  export const {{.Name}}Endpoint = "/grpc/{{.Svc}}/{{.Name}}";
{{.Comment}}  export function {{.Name}}(sender: (req: {{.In}}, endpoint: string) => Promise<{{.Out}}>, req: {{.In}}): { promise: () => Promise<{{.Out}}>, endpoint: string } {
    return {
      promise: () => sender(req, {{.Name}}Endpoint),
      endpoint: {{.Name}}Endpoint
    };
  }
{{end -}}
}
{{- else -}}
{{template "Namespace" $e}}
{{- end}}
{{end}}`

	indexTmplText = `// DO NOT EDIT -- generated
{{range .}}
export * from '{{.}}';{{end}}
`
)

var (
	tmpl      = template.Must(template.New("").Parse(tmplText))
	indexTmpl = template.Must(template.New("").Parse(indexTmplText))
)
