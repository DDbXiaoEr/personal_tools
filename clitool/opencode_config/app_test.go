package main

import (
	"reflect"
	"testing"

	"occonfig/internal/opencode"
)

func TestApplyPickedFileKeepsArgs(t *testing.T) {
	f := &form{}
	f.add(newArea("command", "", 3))
	f.fields[0].setArea("/old/bin\n--arg1\n--arg2")

	m := &model{form: *f, pickTarget: 0}
	m.applyPickedFile("/new/bin")

	got := parseLines(m.form.fields[0].areaText())
	want := []string{"/new/bin", "--arg1", "--arg2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestApplyPickedFileEmpty(t *testing.T) {
	f := &form{}
	f.add(newArea("command", "", 3))

	m := &model{form: *f, pickTarget: 0}
	m.applyPickedFile("/usr/local/bin/mcp")

	got := parseLines(m.form.fields[0].areaText())
	want := []string{"/usr/local/bin/mcp"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSkillNameFromURI(t *testing.T) {
	cases := map[string]string{
		"https://example.com/foo-bar.zip":      "foo-bar",
		"https://example.com/Foo_Bar.zip?dl=1": "foo-bar",
		"/tmp/my.skill.zip":                    "my-skill",
		"":                                     "",
	}
	for in, want := range cases {
		if got := skillNameFromURI(in); got != want {
			t.Errorf("skillNameFromURI(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestApplyFocusFocusesTextarea(t *testing.T) {
	f := &form{}
	f.add(newArea("command", "", 3))
	f.focus = 0
	f.applyFocus()
	if !f.fields[0].area.Focused() {
		t.Fatal("textarea should be focused")
	}
	f.add(newText("cwd", ""))
	f.focus = 1
	f.applyFocus()
	if f.fields[0].area.Focused() {
		t.Fatal("textarea should blur when focus moves")
	}
	if !f.fields[1].input.Focused() {
		t.Fatal("text input should be focused")
	}
}

func TestMCPTypeHidesCommandFields(t *testing.T) {
	f := &form{}
	f.add(
		newText("name", ""),
		newChoice("type", []string{"local", "remote"}, 0),
		newArea("command", "", 3),
		newButton("browse", actionPickCommand),
		newArea("env", "", 2),
		newText("cwd", ""),
		newText("url", ""),
		newArea("headers", "", 2),
		newText("timeout", ""),
		newBool("oauth", false),
		newBool("enabled", true),
	)
	applyMCPTypeVisibility(f)
	if f.fields[mcpFieldCommand].hidden || !f.fields[mcpFieldURL].hidden {
		t.Fatalf("local: command hidden=%v url hidden=%v", f.fields[mcpFieldCommand].hidden, f.fields[mcpFieldURL].hidden)
	}
	f.fields[mcpFieldType].choice = 1
	applyMCPTypeVisibility(f)
	if !f.fields[mcpFieldCommand].hidden || !f.fields[mcpFieldBrowse].hidden {
		t.Fatal("remote should hide command/browse")
	}
	if f.fields[mcpFieldURL].hidden || f.fields[mcpFieldHeaders].hidden {
		t.Fatal("remote should show url/headers")
	}
}

func TestProviderProtocolSelectsNPM(t *testing.T) {
	m := &model{}
	m.buildProviderForm()
	if got := m.form.fields[provFieldProtocol].choiceValue(); got != opencode.ProtocolOpenAI {
		t.Fatalf("default protocol = %q", got)
	}
	if got := m.form.fields[provFieldNPM].text(); got != opencode.NPMOpenAICompatible {
		t.Fatalf("default npm = %q", got)
	}
	fld := m.form.fields[provFieldProtocol]
	fld.choice = 1
	fld.onChoice(&m.form)
	if got := m.form.fields[provFieldNPM].text(); got != opencode.NPMAnthropic {
		t.Fatalf("anthropic npm = %q", got)
	}
}

func TestProviderFormPreservesCustomNPM(t *testing.T) {
	m := &model{editingProvider: "x", editingProviderRaw: []byte(`{"npm":"@ai-sdk/openai"}`)}
	m.buildProviderForm()
	if got := m.form.fields[provFieldProtocol].choiceValue(); got != opencode.ProtocolOpenAI {
		t.Fatalf("protocol = %q", got)
	}
	if got := m.form.fields[provFieldNPM].text(); got != "@ai-sdk/openai" {
		t.Fatalf("custom npm = %q", got)
	}
}

func TestParseKV(t *testing.T) {
	kvs := parseKV("A=1\nB = two\n# comment\nC", "=")
	if len(kvs) != 3 {
		t.Fatalf("got %v", kvs)
	}
	if kvs[1].Key != "B" || kvs[1].Value != "two" {
		t.Errorf("kv[1] = %+v", kvs[1])
	}
	if kvs[2].Key != "C" || kvs[2].Value != "" {
		t.Errorf("kv[2] = %+v", kvs[2])
	}
}
