package spacelift

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal"
	"github.com/spacelift-io/terraform-provider-spacelift/spacelift/internal/structs"
)

func TestImportIDFromIdentity(t *testing.T) {
	t.Parallel()

	azureAttachmentImportID := attachmentImportID(azureIntegrationAttachments, func(attachment *structs.StackAzureIntegrationAttachment) (string, string) {
		return attachment.ID, attachment.IntegrationID
	})
	awsAttachmentImportID := attachmentImportID(awsIntegrationAttachments, func(attachment *structs.StackAWSIntegrationAttachment) (string, string) {
		return attachment.ID, attachment.IntegrationID
	})

	cases := []struct {
		name     string
		importID internal.ImportID
		identity map[string]string
		body     string
		want     string
		wantErr  string
	}{
		{
			name:     "child of a stack",
			importID: stackImportID("schedule_id"),
			identity: map[string]string{"stack_ulid": "U1", "schedule_id": "S1"},
			body:     `{"data":{"stack":{"id":"my-stack","ulid":"U1","name":"My stack"},"module":null}}`,
			want:     "my-stack/S1",
		},
		{
			name:     "webhook of a module",
			importID: webhookImportID,
			identity: map[string]string{"stack_ulid": "U1", "id": "W1"},
			body:     `{"data":{"stack":null,"module":{"id":"my-module","ulid":"U1","name":"my-module"}}}`,
			want:     "module/my-module/W1",
		},
		{
			name:     "no stack or module",
			importID: driftDetectionImportID,
			identity: map[string]string{"stack_ulid": "U1"},
			body:     `{"data":{"stack":null,"module":null}}`,
			wantErr:  "no stack or module has the ULID U1",
		},
		{
			name:     "AWS integration attachment of a stack",
			importID: awsAttachmentImportID,
			identity: map[string]string{"stack_ulid": "U1", "attachment_id": "A2"},
			body:     `{"data":{"stack":{"id":"my-stack","ulid":"U1","name":"My stack","attachedAwsIntegrations":[{"id":"A1","integrationId":"I1"},{"id":"A2","integrationId":"I2"}]},"module":null}}`,
			want:     "I2/my-stack",
		},
		{
			name:     "Azure integration attachment of a module",
			importID: azureAttachmentImportID,
			identity: map[string]string{"stack_ulid": "U1", "attachment_id": "A1"},
			body:     `{"data":{"stack":null,"module":{"id":"my-module","ulid":"U1","name":"my-module","attachedAzureIntegrations":[{"id":"A1","integrationId":"I1"}]}}}`,
			want:     "I1/my-module",
		},
		{
			name:     "attachment that is gone",
			importID: awsAttachmentImportID,
			identity: map[string]string{"stack_ulid": "U1", "attachment_id": "A9"},
			body:     `{"data":{"stack":{"id":"my-stack","ulid":"U1","name":"My stack","attachedAwsIntegrations":[{"id":"A1","integrationId":"I1"}]},"module":null}}`,
			wantErr:  "attachment A9 not found on my-stack",
		},
		{
			name:     "mounted file of a context",
			importID: configElementImportID("relative_path"),
			identity: map[string]string{"parent_ulid": "U1", "relative_path": "dir/file.txt"},
			body:     `{"data":{"stack":null,"module":null,"context":{"id":"my-context","ulid":"U1","name":"My context"}}}`,
			want:     "context/my-context/dir/file.txt",
		},
		{
			name:     "secret header",
			importID: namedWebhookSecretHeaderImportID,
			identity: map[string]string{"webhook_ulid": "U1", "key": "x-key"},
			body:     `{"data":{"namedWebhooksIntegration":{"id":"W1"}}}`,
			want:     "W1/x-key",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(server.Close)

			got, err := tc.importID(t.Context(), tc.identity, internal.NewClient(server.URL, "token", nil, nil))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("got error %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}
