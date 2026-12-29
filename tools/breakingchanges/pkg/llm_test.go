package breakingchanges

import "testing"

func TestResponseText(t *testing.T) {
	tests := []struct {
		name    string
		resp    anthropicResponse
		want    string
		wantErr bool
	}{
		{
			name: "text only",
			resp: anthropicResponse{Content: []contentBlock{{Type: "text", Text: "[]"}}, StopReason: "end_turn"},
			want: "[]",
		},
		{
			name: "thinking block before the text",
			resp: anthropicResponse{Content: []contentBlock{{Type: "thinking"}, {Type: "text", Text: "[]"}}, StopReason: "end_turn"},
			want: "[]",
		},
		{
			name:    "thinking used up the token limit",
			resp:    anthropicResponse{Content: []contentBlock{{Type: "thinking"}}, StopReason: "max_tokens"},
			wantErr: true,
		},
		{
			name:    "refusal",
			resp:    anthropicResponse{StopReason: "refusal"},
			wantErr: true,
		},
		{
			name:    "no content",
			resp:    anthropicResponse{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := responseText(tt.resp)
			if (err != nil) != tt.wantErr {
				t.Fatalf("responseText() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("responseText() = %q, want %q", got, tt.want)
			}
		})
	}
}
