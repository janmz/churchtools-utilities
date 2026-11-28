package ctapi_test

import (
	"encoding/json"
	"testing"

	"github.com/janmz/churchtools-utilities/ctapi"
)

func TestHasChurchToolsAccount(t *testing.T) {
	trueVal := true
	date := "2024-01-01"
	security := "2024-01-02"

	cases := []struct {
		name   string
		person ctapi.Person
		want   bool
	}{
		{
			name:   "empty",
			person: ctapi.Person{},
			want:   false,
		},
		{
			name:   "invitation accepted",
			person: ctapi.Person{InvitationStatus: "accepted"},
			want:   true,
		},
		{
			name:   "invitation pending",
			person: ctapi.Person{InvitationStatus: "pending"},
			want:   true,
		},
		{
			name:   "system user",
			person: ctapi.Person{IsSystemUser: &trueVal},
			want:   true,
		},
		{
			name:   "cms user id",
			person: ctapi.Person{CMSUserID: "max.muster"},
			want:   true,
		},
		{
			name:   "accepted security",
			person: ctapi.Person{AcceptedSecurity: &security},
			want:   true,
		},
		{
			name: "privacy policy",
			person: ctapi.Person{
				PrivacyPolicyAgreement: &ctapi.PrivacyPolicyAgreement{Date: &date},
			},
			want: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.person.HasChurchToolsAccount(); got != tc.want {
				t.Fatalf("HasChurchToolsAccount() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExportStatusLabel(t *testing.T) {
	trueVal := true
	cases := []struct {
		name   string
		person ctapi.Person
		want   string
	}{
		{name: "new", person: ctapi.Person{}, want: "NEU"},
		{name: "pending", person: ctapi.Person{InvitationStatus: "pending"}, want: "Eingeladen"},
		{name: "accepted", person: ctapi.Person{InvitationStatus: "accepted"}, want: "Registriert"},
		{name: "system user", person: ctapi.Person{IsSystemUser: &trueVal}, want: "Registriert"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.person.ExportStatusLabel(); got != tc.want {
				t.Fatalf("ExportStatusLabel() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPrivacyPolicyAgreementUnmarshalArray(t *testing.T) {
	var person ctapi.Person
	if err := json.Unmarshal([]byte(`{
		"id": 1,
		"privacyPolicyAgreement": [{"date": "2024-05-01"}]
	}`), &person); err != nil {
		t.Fatal(err)
	}
	if !person.HasChurchToolsAccount() {
		t.Fatal("expected account from array privacyPolicyAgreement")
	}
}

func TestPrivacyPolicyAgreementUnmarshalObject(t *testing.T) {
	var person ctapi.Person
	if err := json.Unmarshal([]byte(`{
		"id": 1,
		"privacyPolicyAgreement": {"date": "2024-05-01"}
	}`), &person); err != nil {
		t.Fatal(err)
	}
	if !person.HasChurchToolsAccount() {
		t.Fatal("expected account from object privacyPolicyAgreement")
	}
}
