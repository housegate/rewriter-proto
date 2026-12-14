package pb

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestErrorExecutionContext(t *testing.T) {
	req := &RewriteErrorMessageRequest{
		Sql: "select 1", ErrorMessage: "failed", Options: []*RewriteOption{{}},
		ExecutedSql: proto.String("select 2"), RedactedLiterals: []string{"one", "two"}, RefuseMetadataAccess: true,
	}
	for i, name := range []protoreflect.Name{"sql", "error_message", "options", "executed_sql", "redacted_literals", "refuse_metadata_access"} {
		if f := req.ProtoReflect().Descriptor().Fields().ByName(name); f == nil || int(f.Number()) != i+1 {
			t.Fatalf("unexpected field number for %s", name)
		}
	}
	for _, sql := range []*string{nil, proto.String(""), req.ExecutedSql} {
		req.ExecutedSql = sql
		wire, err := proto.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		var got RewriteErrorMessageRequest
		if err := proto.Unmarshal(wire, &got); err != nil || !proto.Equal(req, &got) {
			t.Fatal("execution context failed to round trip")
		}
	}
	var resp RewriteErrorMessageResponse
	if err := proto.Unmarshal([]byte("\x1a\x03old"), &resp); err != nil || resp.GetExecutionContextApplied() {
		t.Fatal("legacy response acknowledged execution context")
	}
	resp.Reset()
	resp.ExecutionContextApplied = true
	wire, err := proto.Marshal(&resp)
	if err != nil || string(wire) != "\x20\x01" {
		t.Fatal("unexpected acknowledgement encoding")
	}
}
