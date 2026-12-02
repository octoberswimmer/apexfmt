package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runRoot runs RootCmd with args and stdin, and returns what it wrote to
// standard output and the error it returned.
func runRoot(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	for _, name := range []string{"write", "list", "verbose", "soql", "anonymous"} {
		f := RootCmd.Flags().Lookup(name)
		f.Value.Set(f.DefValue)
		f.Changed = false
	}

	in, err := os.CreateTemp(t.TempDir(), "stdin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.WriteString(stdin); err != nil {
		t.Fatal(err)
	}
	if _, err := in.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdin, oldStdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, w
	defer func() { os.Stdin, os.Stdout = oldStdin, oldStdout }()

	output := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		output <- string(b)
	}()
	RootCmd.SetArgs(args)
	RootCmd.SilenceUsage = true
	RootCmd.SilenceErrors = true
	runErr := RootCmd.Execute()
	w.Close()
	return <-output, runErr
}

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// apexfmt prints each formatted source with fmt.Println, so standard output
// ends with an empty line after the source's final newline, as it does for
// class files.
func Test_apexfmt_formats_standard_input_as_anonymous_apex_with_the_anonymous_flag(t *testing.T) {
	for _, flag := range []string{"--anonymous", "-a"} {
		t.Run(flag, func(t *testing.T) {
			out, err := runRoot(t, "Integer i=1;\nif(i>0){System.debug(i);}", flag)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if want := "Integer i = 1;\nif (i > 0) {\n\tSystem.debug(i);\n}\n\n"; out != want {
				t.Errorf("got %q, want %q", out, want)
			}
		})
	}
}

func Test_apexfmt_formats_an_apex_file_as_anonymous_apex_without_the_flag(t *testing.T) {
	path := writeFile(t, "script.apex", "System.debug( 'x' );")
	out, err := runRoot(t, "", path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "System.debug('x');\n\n"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func Test_apexfmt_writes_a_file_formatted_as_anonymous_apex_with_the_anonymous_flag(t *testing.T) {
	path := writeFile(t, "script.txt", "Integer i=1;")
	if out, err := runRoot(t, "", "-a", "-w", path); err != nil || out != "" {
		t.Fatalf("got output %q, error %v", out, err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Integer i = 1;\n"; string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func Test_apexfmt_rejects_the_anonymous_flag_with_the_soql_flag(t *testing.T) {
	_, err := runRoot(t, "SELECT Id FROM Account", "-a", "-s")
	if err == nil || !strings.Contains(err.Error(), "[anonymous soql] were all set") {
		t.Errorf("got error %v", err)
	}
}
