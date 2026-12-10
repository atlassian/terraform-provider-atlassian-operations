package provider

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/atlassian/terraform-provider-atlassian-operations/internal/dto"
	"github.com/atlassian/terraform-provider-atlassian-operations/internal/provider/dataModels"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccServiceResource(t *testing.T) {
	serviceName := uuid.NewString()
	teamName := uuid.NewString()
	organizationId := os.Getenv("ATLASSIAN_ACCTEST_ORGANIZATION_ID")
	emailPrimary := os.Getenv("ATLASSIAN_ACCTEST_EMAIL_PRIMARY")
	emailSecondary := os.Getenv("ATLASSIAN_ACCTEST_EMAIL_SECONDARY")

	// updateConfig is the configuration of the update steps, with these stakeholder users.
	updateConfig := func(stakeholderUsers ...string) string {
		return providerConfig + `
data "atlassian-operations_user" "test1" {
	email_address = "` + emailPrimary + `"
  	organization_id = "` + organizationId + `"
}

data "atlassian-operations_user" "test2" {
	email_address = "` + emailSecondary + `"
  	organization_id = "` + organizationId + `"
}

resource "atlassian-operations_team" "example" {
  organization_id = "` + organizationId + `"
  description = "This is a team created by Terraform"
  display_name = "` + teamName + `"
  team_type = "MEMBER_INVITE"
  member = [
    {
      account_id = data.atlassian-operations_user.test1.account_id
    }
  ]
}

resource "atlassian-operations_service" "example" {
  name        = "` + serviceName + ` - Updated"
  description = "Updated Test JSM Service Description"
  tier        = 2
  type        = "BUSINESS_SERVICES"
  change_approvers = {
    groups = [
      "af4a5948-3c4d-4703-834e-404b02c8b313"
    ]
  }
  responders = {
    users = [
      data.atlassian-operations_user.test1.account_id
    ]
    teams = []
  }
  stakeholders = {
    users = [
      ` + strings.Join(stakeholderUsers, ",\n      ") + `
    ]
  }
  projects = {
    ids = [
      "10001"
    ]
  }
}`
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			if organizationId == "" {
				t.Fatal("ATLASSIAN_ACCTEST_ORGANIZATION_ID must be set for acceptance tests")
			}
			if emailPrimary == "" {
				t.Fatal("ATLASSIAN_ACCTEST_EMAIL_PRIMARY must be set for acceptance tests")
			}
			if emailSecondary == "" {
				t.Fatal("ATLASSIAN_ACCTEST_EMAIL_SECONDARY must be set for acceptance tests")
			}
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: providerConfig + `
data "atlassian-operations_user" "test1" {
	email_address = "` + emailPrimary + `"
  	organization_id = "` + organizationId + `"
}

resource "atlassian-operations_team" "example" {
  organization_id = "` + organizationId + `"
  description = "This is a team created by Terraform"
  display_name = "` + teamName + `"
  team_type = "MEMBER_INVITE"
  member = [
    {
      account_id = data.atlassian-operations_user.test1.account_id
    }
  ]
}

resource "atlassian-operations_service" "example" {
  name        = "` + serviceName + `"
  description = "Test JSM Service Description"
  tier        = 3
  type        = "BUSINESS_SERVICES"
  owner = atlassian-operations_team.example.id
  change_approvers = {
    groups = [
      "af4a5948-3c4d-4703-834e-404b02c8b313"
    ]
  }
  responders = {
    users = [
      data.atlassian-operations_user.test1.account_id
    ]
    teams = [
      atlassian-operations_team.example.id
    ]
  }
  stakeholders = {
    users = [
      data.atlassian-operations_user.test1.account_id
    ]
  }
  projects = {
    ids = [
      "10001"
    ]
  }
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "name", serviceName),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "description", "Test JSM Service Description"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "tier", "3"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "type", "BUSINESS_SERVICES"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "owner", "atlassian-operations_team.example", "id"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "change_approvers.groups.0", "af4a5948-3c4d-4703-834e-404b02c8b313"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "responders.users.0", "data.atlassian-operations_user.test1", "account_id"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "responders.teams.0", "atlassian-operations_team.example", "id"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "stakeholders.users.0", "data.atlassian-operations_user.test1", "account_id"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "projects.ids.0", "10001"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "atlassian-operations_service.example",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: updateConfig("data.atlassian-operations_user.test1.account_id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "name", serviceName+" - Updated"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "description", "Updated Test JSM Service Description"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "tier", "2"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "type", "BUSINESS_SERVICES"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "change_approvers.groups.0", "af4a5948-3c4d-4703-834e-404b02c8b313"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "responders.users.0", "data.atlassian-operations_user.test1", "account_id"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "stakeholders.users.0", "data.atlassian-operations_user.test1", "account_id"),
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "projects.ids.0", "10001"),
				),
			},
			// Two stakeholders: Terraform must keep the planned order, whatever order the API returns them in.
			{
				Config: updateConfig("data.atlassian-operations_user.test1.account_id", "data.atlassian-operations_user.test2.account_id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "stakeholders.users.#", "2"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "stakeholders.users.0", "data.atlassian-operations_user.test1", "account_id"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "stakeholders.users.1", "data.atlassian-operations_user.test2", "account_id"),
				),
			},
			// The same two stakeholders in reverse order: only the order changes.
			{
				Config: updateConfig("data.atlassian-operations_user.test2.account_id", "data.atlassian-operations_user.test1.account_id"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("atlassian-operations_service.example", "stakeholders.users.#", "2"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "stakeholders.users.0", "data.atlassian-operations_user.test2", "account_id"),
					resource.TestCheckResourceAttrPair("atlassian-operations_service.example", "stakeholders.users.1", "data.atlassian-operations_user.test1", "account_id"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

// Stakeholder account IDs used by the tests. Each one belongs to a different user.
const (
	stakeholderLegacyID   = "6255752b1a2b3c4d5e6f7a8b"
	stakeholderNewStyleID = "712020:c7219a46-5b1e-4c3d-9f2a-0e8d7c6b5a41"
	// stakeholderConvertedID is a user who isn't in the plan.
	stakeholderConvertedID = "712020:0d9b5c2e-8f41-4a7d-b6e3-1c2d3e4f5a6b"
)

// TestNormalizeStakeholdersOrder_SameUsersInDifferentOrder: the API returns the same stakeholders in a different
// order. The planned order must be kept.
func TestNormalizeStakeholdersOrder_SameUsersInDifferentOrder(t *testing.T) {
	planned := &dto.ServiceDto{Stakeholders: &dto.StakeholdersDto{Users: []string{stakeholderLegacyID, stakeholderNewStyleID}}}
	received := &dto.ServiceDto{Stakeholders: &dto.StakeholdersDto{Users: []string{stakeholderNewStyleID, stakeholderLegacyID}}}

	normalizeStakeholdersOrder(planned, received)

	want := []string{stakeholderLegacyID, stakeholderNewStyleID}
	if !slices.Equal(received.Stakeholders.Users, want) {
		t.Errorf("stakeholders.users = %q, want the planned order %q", received.Stakeholders.Users, want)
	}
}

// TestNormalizeStakeholdersOrder_DifferentUsers: the API returns a different user. Its list must be kept as it is,
// so that Terraform still reports the change.
func TestNormalizeStakeholdersOrder_DifferentUsers(t *testing.T) {
	planned := &dto.ServiceDto{Stakeholders: &dto.StakeholdersDto{Users: []string{stakeholderLegacyID, stakeholderNewStyleID}}}
	received := &dto.ServiceDto{Stakeholders: &dto.StakeholdersDto{Users: []string{stakeholderNewStyleID, stakeholderConvertedID}}}

	normalizeStakeholdersOrder(planned, received)

	want := []string{stakeholderNewStyleID, stakeholderConvertedID}
	if !slices.Equal(received.Stakeholders.Users, want) {
		t.Errorf("stakeholders.users = %q, want the API's list unchanged %q", received.Stakeholders.Users, want)
	}
}

// TestNormalizeStakeholdersOrder_FullResponsePayload decodes a complete service response the way the provider does
// (json.Unmarshal into dto.ServiceDto), with the stakeholders in a different order than planned, then checks what is
// saved in Terraform state.
func TestNormalizeStakeholdersOrder_FullResponsePayload(t *testing.T) {
	ctx := context.Background()
	response := `{
		"id": "3f6c2a9e-8d41-4b7a-9c5e-1a2b3c4d5e6f",
		"name": "Payments",
		"description": "Payments service",
		"tier": 2,
		"type": "BUSINESS_SERVICES",
		"owner": "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a",
		"changeApprovers": {"groups": ["af4a5948-3c4d-4703-834e-404b02c8b313"]},
		"responders": {"users": ["` + stakeholderLegacyID + `"], "teams": ["9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a"]},
		"stakeholders": {"users": ["` + stakeholderNewStyleID + `", "` + stakeholderLegacyID + `"]},
		"projects": {"ids": ["10001"]}
	}`
	planned := &dto.ServiceDto{Stakeholders: &dto.StakeholdersDto{Users: []string{stakeholderLegacyID, stakeholderNewStyleID}}}

	var received dto.ServiceDto
	if err := json.Unmarshal([]byte(response), &received); err != nil {
		t.Fatalf("decoding the response: %v", err)
	}
	normalizeStakeholdersOrder(planned, &received)
	state, diags := ServiceDtoToModel(ctx, &received)
	if diags.HasError() {
		t.Fatalf("ServiceDtoToModel: %v", diags)
	}

	var stakeholders dataModels.StakeholdersModel
	if diags := state.Stakeholders.As(ctx, &stakeholders, basetypes.ObjectAsOptions{}); diags.HasError() {
		t.Fatalf("stakeholders: %v", diags)
	}
	var users []string
	if diags := stakeholders.Users.ElementsAs(ctx, &users, false); diags.HasError() {
		t.Fatalf("stakeholders.users: %v", diags)
	}
	want := []string{stakeholderLegacyID, stakeholderNewStyleID}
	if !slices.Equal(users, want) {
		t.Errorf("stakeholders.users in state = %q, want the planned order %q", users, want)
	}
	if state.ID.ValueString() != "3f6c2a9e-8d41-4b7a-9c5e-1a2b3c4d5e6f" || state.Name.ValueString() != "Payments" || state.Tier.ValueInt32() != 2 {
		t.Errorf("other fields: id=%q name=%q tier=%d, want the values from the response",
			state.ID.ValueString(), state.Name.ValueString(), state.Tier.ValueInt32())
	}
}
