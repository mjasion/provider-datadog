/*
Copyright 2026 Upbound Inc.
*/

package config

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// The external name starts out as the name of the managed resource. The id must
// resolve to the application id regardless, because the upstream Read never
// fills it in.
func TestRUMRetentionFiltersOrderExternalName(t *testing.T) {
	const applicationID = "573fb00e-e1be-11f1-8729-2ee1bd86e8ac"
	externalName := terraformPluginFrameworkExternalNameConfigs["datadog_rum_retention_filters_order"]

	type want struct {
		id           string
		externalName string
	}
	cases := map[string]struct {
		args string
		want want
	}{
		"ExternalNameFromMetadataName": {
			args: "my-order",
			want: want{id: applicationID, externalName: applicationID},
		},
		"ExternalNameFromState": {
			args: applicationID,
			want: want{id: applicationID, externalName: applicationID},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			id, err := externalName.GetIDFn(context.Background(), tc.args, map[string]any{"application_id": applicationID}, nil)
			if err != nil {
				t.Fatalf("GetIDFn(...): unexpected error: %v", err)
			}
			got, err := externalName.GetExternalNameFn(map[string]any{"id": id})
			if err != nil {
				t.Fatalf("GetExternalNameFn(...): unexpected error: %v", err)
			}
			if diff := cmp.Diff(tc.want, want{id: id, externalName: got}, cmp.AllowUnexported(want{})); diff != "" {
				t.Errorf("id and external name: -want, +got:\n%s", diff)
			}
		})
	}
}
