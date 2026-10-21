package notify

import (
	"context"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Template data must have no exported methods because text/template can invoke them. Expose only plain data fields.
func TestTemplateContextHasNoMethods(t *testing.T) {
	for _, v := range []any{webhookTemplateData{}, webhookItem{}} {
		typ := reflect.TypeOf(v)
		if n := typ.NumMethod(); n != 0 {
			var names []string
			for i := 0; i < n; i++ {
				names = append(names, typ.Method(i).Name)
			}
			t.Fatalf("%s exposes %d methods (%s), granting their capabilities to template authors", typ.Name(), n, strings.Join(names, ", "))
		}
	}
}

func TestTemplateFuncsAreMinimal(t *testing.T) {
	var got []string
	for name := range webhookTemplateFuncs {
		got = append(got, name)
	}
	sort.Strings(got)
	want := []string{"json", "jsons"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Template functions = %v, want %v; do not expose filesystem, network, or command access", got, want)
	}
}

func TestTemplateCannotReachUnknownData(t *testing.T) {
	_, err := renderWebhookBody(`{"x": {{.Environment}}, "y": {{.Env}}}`, singleMsg())
	if err == nil {
		t.Fatal("TestTemplateCannotReachUnknownData: unexpected result")
	}

	for _, leak := range []string{"SQLinjection", "parameter id"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("TestTemplateCannotReachUnknownData: unexpected result (%q, %v)", leak, err)
		}
	}
}

func TestTemplateRenderFailsPermanently(t *testing.T) {
	cfg := map[string]any{
		"url":           "https://example.com/hook",
		"body_template": `{{.Items.`,
	}
	if err := (webhookChannel{}).Validate(cfg); err == nil {
		t.Fatal("TestTemplateRenderFailsPermanently: unexpected result")
	}

	_, err := (webhookChannel{}).Send(context.Background(), cfg, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("TestTemplateRenderFailsPermanently: unexpected result (%v)", err)
	}
}

func TestTemplateCanOnlyProduceJSON(t *testing.T) {

	ok := map[string]any{"url": "https://example.com/hook", "body_template": `{"t":{{json .Title}}}`}
	if err := (webhookChannel{}).Validate(ok); err != nil {
		t.Fatalf("TestTemplateCanOnlyProduceJSON: unexpected result (%v)", err)
	}

	bad := map[string]any{"url": "http://127.0.0.1:1/hook", "body_template": `not json {{.Count}}`}
	_, err := (webhookChannel{}).Send(context.Background(), bad, singleMsg())
	if err == nil || !IsPermanent(err) {
		t.Fatalf("TestTemplateCanOnlyProduceJSON: unexpected result (%v)", err)
	}
	if !strings.Contains(err.Error(), "valid JSON") {
		t.Errorf("TestTemplateCanOnlyProduceJSON: unexpected result (%v)", err)
	}
}
