package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
	"text/template"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

//go:embed elements.yaml
var elementsYAML []byte

//go:embed datasource.go.tmpl
var datasourceGoTmpl []byte

type Schema struct {
	Elements         []Element   `yaml:"elements"`
	GlobalAttributes []Attribute `yaml:"global_attributes"`
}

type Element struct {
	Name        string      `yaml:"name"`
	URL         string      `yaml:"url"`
	Description string      `yaml:"desc"`
	Attributes  []Attribute `yaml:"attributes"`
}

type Attribute struct {
	Name        string `yaml:"name"`
	URL         string `yaml:"url"`
	Description string `yaml:"desc"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var schema Schema
	if err := yaml.Unmarshal(elementsYAML, &schema); err != nil {
		return fmt.Errorf("failed to unmarshal elements.yaml: %w", err)
	}

	for _, elm := range schema.Elements {
		funcMap := map[string]interface{}{
			"title": title,
			"escapeQuote": func(s string) string {
				return strings.ReplaceAll(s, "\"", "\\\"")
			},
			"dashToUnderscore": func(s string) string {
				return strings.ReplaceAll(s, "-", "_")
			},
		}

		t, err := template.New("resource").Funcs(funcMap).Parse(string(datasourceGoTmpl))
		if err != nil {
			return fmt.Errorf("failed to parse template: %w", err)
		}

		attrsmap := map[string]struct{}{}
		for _, attr := range elm.Attributes {
			attrsmap[attr.Name] = struct{}{}
		}
		for _, attr := range schema.GlobalAttributes {
			if _, ok := attrsmap[attr.Name]; !ok {
				elm.Attributes = append(elm.Attributes, attr)
				attrsmap[attr.Name] = struct{}{}
			}
		}

		p := fmt.Sprintf("./internal/datasources/%s.generated.go", elm.Name)
		if err := writeDataSource(p, t, elm); err != nil {
			return err
		}
	}

	return nil
}

// writeDataSource renders one element's data source into p and closes it
// before returning, so a failed write surfaces as an error rather than a
// truncated generated file.
func writeDataSource(p string, t *template.Template, elm Element) (err error) {
	f, err := os.Create(p)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", p, err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close file %s: %w", p, cerr)
		}
	}()

	if err := t.Execute(f, elm); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

func title(s string) string {
	return cases.Title(language.Dutch).String(strings.ReplaceAll(s, "-", "_"))
}
