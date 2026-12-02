package contracttest

import (
	"testing"

	paymentv1 "github.com/Kaivodev/protobuf/gen/go/aipay/payment/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// A159 S2b: payment signs the ABI v4 order facts into the two events that start
// reconciliation's verification queries. The field is a message, so it has
// presence and ABI v3 events encode no new bytes.
func TestS2bUpstreamOrderFacts(t *testing.T) {
	for _, want := range []struct {
		msg    interface{ ProtoReflect() protoreflect.Message }
		number protoreflect.FieldNumber
		fields int
	}{
		{&paymentv1.OrderPaid{}, 8, 8},
		{&paymentv1.OrderCancellationVerificationRequested{}, 5, 5},
	} {
		desc := want.msg.ProtoReflect().Descriptor()
		field := desc.Fields().ByName("upstream_facts")
		if desc.Fields().Len() != want.fields || field == nil || field.Number() != want.number ||
			field.Kind() != protoreflect.MessageKind || field.IsList() || !field.HasPresence() ||
			field.Message().FullName() != "aipay.payment.v1.UpstreamOrderFacts" {
			t.Fatalf("%s: unexpected upstream_facts", desc.FullName())
		}
	}
	facts := (&paymentv1.UpstreamOrderFacts{}).ProtoReflect().Descriptor()
	ref := (&paymentv1.UpstreamReference{}).ProtoReflect().Descriptor()
	for _, want := range []struct {
		desc   protoreflect.MessageDescriptor
		name   protoreflect.Name
		number protoreflect.FieldNumber
		kind   protoreflect.Kind
		list   bool
		typ    protoreflect.FullName
	}{
		{facts, "created_at", 1, protoreflect.MessageKind, false, "google.protobuf.Timestamp"},
		{facts, "pay_before", 2, protoreflect.MessageKind, false, "google.protobuf.Timestamp"},
		{facts, "references", 3, protoreflect.MessageKind, true, "aipay.payment.v1.UpstreamReference"},
		{ref, "name", 1, protoreflect.StringKind, false, ""},
		{ref, "value", 2, protoreflect.StringKind, false, ""},
	} {
		field := want.desc.Fields().ByName(want.name)
		if field == nil || field.Number() != want.number || field.Kind() != want.kind || field.IsList() != want.list ||
			field.HasOptionalKeyword() || field.ContainingOneof() != nil ||
			want.typ != "" && field.Message().FullName() != want.typ {
			t.Errorf("%s.%s: unexpected field", want.desc.FullName(), want.name)
		}
	}
	if facts.Fields().Len() != 3 || ref.Fields().Len() != 2 {
		t.Fatal("unexpected order facts shape")
	}
}

// A159 S6b: backend passes the path after the callback key for packages that
// route by address. Optional, so requests on other addresses encode no new bytes.
func TestS6bCallbackPathSuffix(t *testing.T) {
	desc := (&paymentv1.HandleUpstreamCallbackRequest{}).ProtoReflect().Descriptor()
	field := desc.Fields().ByName("path_suffix")
	if desc.Fields().Len() != 8 || field == nil || field.Number() != 8 || field.Kind() != protoreflect.StringKind ||
		!field.HasOptionalKeyword() || field.IsList() {
		t.Fatal("unexpected path_suffix")
	}
}
