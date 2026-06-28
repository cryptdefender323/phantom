package alias


import "testing"

const (
	sample1 = `{
	"name": "test1",
	"command_name": "test1",
	"version": "1.0.0",
	"repo_url": "https://example.com/",
	"help": "some help",
	"entrypoint": "foo",
	"allow_args": true,
	"default_args": "bar",
	"is_reflective": true,
	"is_assembly": true,
	"files": [
		{
			"os": "windows",
			"arch": "amd64",
			"path": "foo/test1.dll"
		}
	]
}`
)

func TestParseAliasManifest(t *testing.T) {
	alias1, err := ParseAliasManifest([]byte(sample1))
	if err != nil {
		t.Errorf("Error parsing alias manifest: %s", err)
	}

	if alias1.Name != "test1" {
		t.Errorf("Expected name to be 'test1', got '%s'", alias1.Name)
	}

	if alias1.CommandName != "test1" {
		t.Errorf("Expected command_name to be 'test1', got '%s'", alias1.CommandName)
	}

	if alias1.Version != "1.0.0" {
		t.Errorf("Expected version to be '1.0.0', got '%s'", alias1.Version)
	}

	if alias1.RepoURL != "https://example.com/" {
		t.Errorf("Expected repo_url to be 'https://example.com/', got '%s'", alias1.RepoURL)
	}

	if alias1.Help != "some help" {
		t.Errorf("Expected help to be 'some help', got '%s'", alias1.Help)
	}

	if alias1.Entrypoint != "foo" {
		t.Errorf("Expected entrypoint to be 'foo', got '%s'", alias1.Entrypoint)
	}

	if !alias1.AllowArgs {
		t.Errorf("Expected allow_args to be true, got false")
	}

	if alias1.DefaultArgs != "bar" {
		t.Errorf("Expected default_args to be 'bar', got '%s'", alias1.DefaultArgs)
	}

	if !alias1.IsReflective {
		t.Errorf("Expected is_reflective to be true, got false")
	}

	if !alias1.IsAssembly {
		t.Errorf("Expected is_assembly to be true, got false")
	}
}
