package tygo

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToSnakeCase(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"":               "",
		"a":              "a",
		"A":              "a",
		"ID":             "id",
		"UserID":         "user_id",
		"UserName":       "user_name",
		"HTTPServer":     "http_server",
		"XMLHttpRequest": "xml_http_request",
		"ParseURLString": "parse_url_string",
		"Field2Name":     "field2_name",
		"Int64ID":        "int64_id",
		"Foo_Bar":        "foo_bar",
		"lowerCamel":     "lower_camel",
		"ABC":            "abc",
	}
	for in, want := range cases {
		assert.Equal(t, want, toSnakeCase(in), "input %q", in)
	}
}

func TestToCamelCase(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"":               "",
		"a":              "a",
		"A":              "a",
		"ID":             "id",
		"UserID":         "userId",
		"UserName":       "userName",
		"HTTPServer":     "httpServer",
		"XMLHttpRequest": "xmlHttpRequest",
		"ParseURLString": "parseUrlString",
		"Field2Name":     "field2Name",
		"Foo_Bar":        "fooBar",
		"Foo__Bar":       "fooBar",
		"ABC":            "abc",
	}
	for in, want := range cases {
		assert.Equal(t, want, toCamelCase(in), "input %q", in)
	}
}

func TestNormalizeFlavor(t *testing.T) {
	t.Parallel()

	valid := map[string]string{
		"":        "default",
		"default": "default",
		"yaml":    "yaml",
		"snake":   "snake",
		"camel":   "camel",
	}
	for in, want := range valid {
		got, err := normalizeFlavor(in)
		require.NoError(t, err, "input %q", in)
		assert.Equal(t, want, got)
	}

	_, err := normalizeFlavor("pascal")
	assert.Error(t, err)
}

func TestNormalizePreserveComments(t *testing.T) {
	t.Parallel()

	valid := map[string]string{
		"":        "default",
		"default": "default",
		"types":   "types",
		"none":    "none",
	}
	for in, want := range valid {
		got, err := normalizePreserveComments(in)
		require.NoError(t, err, "input %q", in)
		assert.Equal(t, want, got)
	}

	_, err := normalizePreserveComments("all")
	assert.Error(t, err)
}

func TestNormalizeOptionalType(t *testing.T) {
	t.Parallel()

	valid := map[string]string{
		"":          "undefined",
		"default":   "undefined",
		"undefined": "undefined",
		"null":      "null",
	}
	for in, want := range valid {
		got, err := normalizeOptionalType(in)
		require.NoError(t, err, "input %q", in)
		assert.Equal(t, want, got)
	}

	_, err := normalizeOptionalType("never")
	assert.Error(t, err)
}

func TestNormalizeEnumStyle(t *testing.T) {
	t.Parallel()

	valid := map[string]string{
		"":      "const",
		"const": "const",
		"enum":  "enum",
		"union": "union",
	}
	for in, want := range valid {
		got, err := normalizeEnumStyle(in)
		require.NoError(t, err, "input %q", in)
		assert.Equal(t, want, got)
	}

	_, err := normalizeEnumStyle("class")
	assert.Error(t, err)
}

func TestPackageConfigNormalizeDefaults(t *testing.T) {
	t.Parallel()

	pc, err := PackageConfig{Path: "x"}.Normalize()
	require.NoError(t, err)
	assert.Equal(t, "  ", pc.Indent)
	assert.Equal(t, defaultFallbackType, pc.FallbackType)
	assert.Equal(t, "default", pc.PreserveComments)
	assert.Equal(t, "const", pc.EnumStyle)
	assert.Equal(t, "default", pc.Flavor)
	assert.Equal(t, "undefined", pc.OptionalType)
}

func TestPackageConfigNormalizeRejectsInvalidValues(t *testing.T) {
	t.Parallel()

	_, err := PackageConfig{Path: "x", Flavor: "bogus"}.Normalize()
	assert.ErrorContains(t, err, "invalid flavor")

	_, err = PackageConfig{Path: "x", PreserveComments: "bogus"}.Normalize()
	assert.ErrorContains(t, err, "invalid preserve_comments")

	_, err = PackageConfig{Path: "x", OptionalType: "bogus"}.Normalize()
	assert.ErrorContains(t, err, "invalid optional_type")

	_, err = PackageConfig{Path: "x", EnumStyle: "bogus"}.Normalize()
	assert.ErrorContains(t, err, "invalid enum_style")
}

func TestIsFileIgnored(t *testing.T) {
	t.Parallel()

	// No include or exclude lists: nothing is ignored
	assert.False(t, PackageConfig{}.IsFileIgnored("/a/b/c.go"))

	excluded := PackageConfig{ExcludeFiles: []string{"skip.go"}}
	assert.True(t, excluded.IsFileIgnored("/a/skip.go"))
	assert.False(t, excluded.IsFileIgnored("/a/keep.go"))

	included := PackageConfig{IncludeFiles: []string{"keep.go"}}
	assert.False(t, included.IsFileIgnored("/a/keep.go"))
	assert.True(t, included.IsFileIgnored("/a/other.go"))
}

func TestResolvedOutputPath(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "/pkg/index.ts", PackageConfig{}.ResolvedOutputPath("/pkg"))
	assert.Equal(t, "out/index.ts", PackageConfig{OutputPath: "out"}.ResolvedOutputPath("/pkg"))
	assert.Equal(t, "out/types.ts", PackageConfig{OutputPath: "out/types.ts"}.ResolvedOutputPath("/pkg"))
}

func TestMergeMappingsPackageOverridesGlobal(t *testing.T) {
	t.Parallel()

	c := Config{TypeMappings: map[string]string{"a.A": "global", "b.B": "global"}}
	merged := c.mergeMappings(map[string]string{"b.B": "package"})

	assert.Equal(t, map[string]string{"a.A": "global", "b.B": "package"}, merged)
}

func TestConfigPackageNames(t *testing.T) {
	t.Parallel()

	c := Config{Packages: []*PackageConfig{{Path: "one"}, {Path: "two"}}}
	assert.Equal(t, []string{"one", "two"}, c.PackageNames())
}

func TestSnakeAndCamelFlavorsGenerateFieldNames(t *testing.T) {
	t.Parallel()

	goCode := `type T struct {
	UserID string
	Tagged string ` + "`json:\"TaggedName\"`" + `
}`

	snake, err := ConvertGoToTypescript(goCode, PackageConfig{Flavor: "snake"})
	require.NoError(t, err)
	assert.Contains(t, snake, "user_id: string;")
	assert.Contains(t, snake, "TaggedName: string;")

	camel, err := ConvertGoToTypescript(goCode, PackageConfig{Flavor: "camel"})
	require.NoError(t, err)
	assert.Contains(t, camel, "userId: string;")
	assert.Contains(t, camel, "taggedName: string;")
}
