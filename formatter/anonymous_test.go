package formatter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// formatAnonymous formats src as anonymous Apex.
func formatAnonymous(t *testing.T, src string) string {
	t.Helper()
	got, err := NewFormatter("", strings.NewReader(src)).SetAnonymous(true).Formatted()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return got
}

// The statements of an anonymous unit get the same comments, blank lines
// and indentation as the same statements in a method body.
func Test_formatter_formats_anonymous_apex_like_a_method_body(t *testing.T) {
	body := "// header comment\n\n\nInteger i = 1;   // trailing\n\n\n/* block */\nSystem.debug(i);\nif (i > 0) { i++; }\n// final comment"
	if got, want := formatAnonymous(t, body+"\n"), formatMethodBody(t, body)+"\n"; got != want {
		t.Errorf("anonymous: %q\nmethod body: %q", got, want)
	}
}

func Test_formatter_reports_syntax_errors_in_anonymous_apex(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"missing expression", "Integer i = ;\n", "line 1:12"},
		{"unmatched closing brace", "System.debug(1);\n}\n", "line 2:0 extraneous input '}'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewFormatter("", strings.NewReader(tt.src)).SetAnonymous(true).Formatted()
			if err == nil {
				t.Fatalf("expected a syntax error, got %q", got)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func Test_formatter_parses_apex_files_as_anonymous_apex(t *testing.T) {
	dir := t.TempDir()
	for name, wantErr := range map[string]bool{"script.apex": false, "Script.APEX": false, "Script.cls": true} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("System.debug('x');\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := NewFormatter(path, nil).Formatted()
		if wantErr {
			if err == nil {
				t.Errorf("%s: expected a syntax error, got %q", name, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		if got != "System.debug('x');\n" {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func Test_formatter_parses_a_file_with_another_extension_as_anonymous_apex_when_asked(t *testing.T) {
	path := filepath.Join(t.TempDir(), "script.txt")
	if err := os.WriteFile(path, []byte("System.debug( 'x' );"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := NewFormatter(path, nil).SetAnonymous(true).Formatted()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "System.debug('x');\n" {
		t.Errorf("got %q", got)
	}
}

func Test_formatter_rejects_a_statement_outside_a_class_unless_anonymous(t *testing.T) {
	if got, err := NewFormatter("", strings.NewReader("System.debug(1);\n")).Formatted(); err == nil {
		t.Errorf("expected a syntax error, got %q", got)
	}
}

func Test_formatter_rejects_a_trigger_declaration_in_anonymous_apex(t *testing.T) {
	src := "trigger T on Account (before insert) {}\n"
	if got, err := NewFormatter("", strings.NewReader(src)).SetAnonymous(true).Formatted(); err == nil {
		t.Errorf("expected a syntax error, got %q", got)
	}
}

// A constructor cannot be declared in anonymous Apex, which has no class for
// it to construct.
func Test_formatter_rejects_a_constructor_in_anonymous_apex(t *testing.T) {
	for _, src := range []string{"Foo() {}\n", "public Foo(Integer i) { x = i; }\n"} {
		if got, err := NewFormatter("", strings.NewReader(src)).SetAnonymous(true).Formatted(); err == nil {
			t.Errorf("%q: expected a syntax error, got %q", src, got)
		}
	}
}
