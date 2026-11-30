package contracttest

import (
	"testing"

	commonv1 "github.com/Kaivodev/protobuf/gen/go/aipay/common/v1"
	paymentv1 "github.com/Kaivodev/protobuf/gen/go/aipay/payment/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestV0310Fields(t *testing.T) {
	const configuration = "aipay.payment.v1.PluginEnableConfiguration"
	for _, tc := range []struct {
		message   proto.Message
		number    protoreflect.FieldNumber
		name      protoreflect.Name
		fieldType string
	}{
		{&paymentv1.HandleUpstreamCallbackRequest{}, 7, "callback_key", "string"},
		{&paymentv1.GetCallbackPolicyRequest{}, 2, "callback_key", "string"},
		{&paymentv1.GetCallbackPolicyResponse{}, 7, "allowed_headers", "repeated string"},
		{&paymentv1.GetCallbackPolicyResponse{}, 8, "channel_account_id", "string"},
		{&paymentv1.ChannelAccountView{}, 12, "callback_key", "string"},
		{&paymentv1.PluginEnableConfiguration{}, 1, "credentials_ref", "string"},
		{&paymentv1.PluginEnableConfiguration{}, 2, "credentials_sha256", "bytes"},
		{&paymentv1.PluginEnableConfiguration{}, 3, "config_json", "bytes"},
		{&paymentv1.PluginEnableConfigurationChange{}, 1, "previous", configuration},
		{&paymentv1.PluginEnableConfigurationChange{}, 2, "replacement", configuration},
		{&paymentv1.PluginEnableChange{}, 8, "configuration_change", "optional aipay.payment.v1.PluginEnableConfigurationChange"},
		{&paymentv1.RequestPluginEnableRequest{}, 6, "configuration", "optional " + configuration},
	} {
		message := tc.message.ProtoReflect().Descriptor()
		t.Run(string(message.Name())+"/"+string(tc.name), func(t *testing.T) {
			field := message.Fields().ByNumber(tc.number)
			if field == nil || field.Name() != tc.name {
				t.Fatalf("field %d must be %s", tc.number, tc.name)
			}
			fieldType := field.Kind().String()
			if field.Kind() == protoreflect.MessageKind {
				fieldType = string(field.Message().FullName())
			}
			switch {
			case field.HasOptionalKeyword():
				fieldType = "optional " + fieldType
			case field.IsList():
				fieldType = "repeated " + fieldType
			}
			if fieldType != tc.fieldType {
				t.Errorf("type = %s, want %s", fieldType, tc.fieldType)
			}
			if field.HasPresence() != (field.Kind() == protoreflect.MessageKind) {
				t.Errorf("unexpected presence for %s", field.FullName())
			}
			if group := field.ContainingOneof(); group != nil && !group.IsSynthetic() {
				t.Errorf("%s unexpectedly belongs to %s", field.FullName(), group.Name())
			}
		})
	}

	headers := (&paymentv1.GetCallbackPolicyResponse{}).ProtoReflect().Descriptor().Fields().ByName("allowed_headers")
	if headers == nil || proto.GetExtension(headers.Options(), commonv1.E_MaxItems) != uint32(16) {
		t.Error("allowed_headers must declare a limit of 16")
	}
}

func TestV0310ConfigurationFields(t *testing.T) {
	if got := (&paymentv1.PluginEnableConfiguration{}).ProtoReflect().Descriptor().Fields().Len(); got != 3 {
		t.Errorf("PluginEnableConfiguration has %d fields, want 3", got)
	}
	if got := (&paymentv1.PluginEnableConfigurationChange{}).ProtoReflect().Descriptor().Fields().Len(); got != 2 {
		t.Errorf("PluginEnableConfigurationChange has %d fields, want 2", got)
	}

	channel := &paymentv1.ChannelAccountConfiguration{}
	fields := channel.ProtoReflect().Descriptor().Fields()
	if fields.Len() != 18 {
		t.Fatalf("ChannelAccountConfiguration has %d fields, want 18", fields.Len())
	}
	for number := protoreflect.FieldNumber(1); number <= 18; number++ {
		if fields.ByNumber(number) == nil {
			t.Errorf("ChannelAccountConfiguration is missing field %d", number)
		}
	}
	requireField(t, channel, "payment_instruction_ttl_seconds", 18, protoreflect.Uint32Kind, "")
}
