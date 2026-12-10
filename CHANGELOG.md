## v2.2.1

#### Product:

- Fix to JSDCLOUD-20039. Fixed atlassian-operations_service failing with "Provider produced inconsistent result after apply", and showing a diff on later plans, when the JSM API returns stakeholders.users in a different order than configured. When the API returns the same users in a different order, the provider now keeps the configured order; if the users differ, the change still shows in the plan. No configuration changes or migration are required. If an earlier apply failed with this error, the first plan after upgrading may show a one-time reorder of stakeholders.users; applying it once clears it.

## v2.2.0

- Added opt-in `atlassian-operations_policy_ordering` for coordinated team/global alert policies and team notification policies, with drift detection, import, and non-destructive removal. Existing policy resources and their ordering behavior are unchanged; no migration is required. When opting in, omit top-level `order` on the referenced policies and configure their positions only in the ordering resource.

## v2.1.1

#### Documentation:

- Scoped API Tokens and Service Accounts guide: the Teams UI cannot add a service account to a team, so the recovery steps go through the provider or a human team member; delegating the team type's **Manage teams** and **Delete teams** permissions to a group that contains the service account is documented as the alternative to team membership.

## v2.1.0

#### Product:

- Added the `auth_type` provider setting (`classic`, the default, or `scoped`; also `ATLASSIAN_OPS_AUTH_TYPE`) for scoped API tokens of users and service accounts. It defaults to `scoped` when `email_address` ends in `@serviceaccount.atlassian.com`, because a service account has no classic API token. With `scoped`, teams are managed through the Teams GraphQL API, because the Teams REST API rejects scoped tokens, and for `product_type = "jira-service-desk"` users are looked up through `api.atlassian.com/ex/jira/{cloud_id}`. A user's scoped API tokens are created per product and cannot combine the Teams scopes with the JSM Operations scopes, so the new optional `teams_token` setting (or `ATLASSIAN_OPS_API_TEAMS_TOKEN`) carries the Teams scopes for the team resource and data source; it defaults to `token`, and service accounts (one token with all scopes) do not need it. Classic API token configurations are unchanged. Scoped API tokens and service accounts are supported for `product_type = "jira-service-desk"` only; Compass still requires a classic API token. User contacts, custom roles and notification rules are documented as not supported with service accounts. See the [Scoped API Tokens and Service Accounts](docs/guides/scoped-api-tokens-and-service-accounts.md) guide for the required token scopes and service account requirements.
- The `atlassian-operations_user` data source now reports a rejected token as an authentication error instead of an empty response: a classic token that Jira cannot authenticate (`X-Seraph-LoginReason: AUTHENTICATED_FAILED`), or an invalid or expired scoped token rejected by `api.atlassian.com`. Team errors caused by a token's scopes (a scoped token sent to the Teams REST API, or a token missing a required scope) now say how to fix them.
- The plan-time error for a missing `org_admin_token` now says that it is required for `product_type = "compass"`.
- `atlassian-operations_team` with `auth_type = "scoped"`: Teams GraphQL mutations are sent once and retried only on `429`; reads retry as before.

## v2.0.9

#### Product:

- Fix to bug https://jira.atlassian.com/browse/JSDCLOUD-19677. Fixed a recurring `priority_value = (known after apply)` diff on alert policies with `update_priority = false` and no `priority_value` set. `priority_value` is now planned as null whenever `update_priority` is false and no value is configured.

## v2.0.8

#### Product:

- Added `StartDay` and `EndDay` configuration for the Alert Policy resource.

## v2.0.7

#### Product:

- Fixed perpetual plan drift on `atlassian-operations_api_integration` (JSDCLOUD-19666):
  - `Read` preserves prior state for fields the API response omits (`advanced`, `directions`, `domains`, `maintenance_sources`) instead of overwriting them with zero values.
  - `type_specific_properties` keeps the configured value while the API copy only adds server-side defaulted keys; a value changed on the Atlassian side still wins and is reported as drift.
  - Computed attributes use `UseStateForUnknown`, so an update to one attribute no longer shows the others as `(known after apply)`.
- Fixed `atlassian-operations_integration_action` apply failures ("Provider produced inconsistent result after apply") and perpetual plan drift (JSDCLOUD-19687, JSDCLOUD-19666):
  - `field_mappings` and `type_specific_properties` keep the configured value while the API copy only adds server-side defaulted keys; values changed on the Atlassian side still win and are reported as drift.
  - `Read` preserves prior state for `filter`, `action_mapping`, `field_mappings` and `type_specific_properties` when the API response omits them.
  - These attributes carry `UseStateForUnknown`, so an update to one attribute no longer shows the others as `(known after apply)`.

## v2.0.6

#### Product:

- Fixed team creation failing with `SITE_ID_REQUIRED_FOR_TEAM_API` when `site_id` is omitted by using the provider's `cloud_id` in the create request and subsequent team/member lookups. Explicit `site_id` values are preserved, and omitted resource `site_id` values remain unset in Terraform state.

## v2.0.5

#### Product:

- Fixed schedule rotation restrictions order mismatch by normalizing the response

## v2.0.4

#### Product:

- Fixed a perpetual state drift bug on every alert policy update. The bug was causing Terraform to show redundant changes even though nothing had changed in the alert policy configuration.

## v2.0.3

#### Product:

- Added retry logic for `delete_default_resources`: if an empty list is received, Terraform will retry multiple times to fetch actions before discarding directly.
- Added more detailed logs for the `delete_default_resources` flow.

## v2.0.2

#### Product:

- Support optional `site_id` in team resource import for site-scoped teams.

## v2.0.1

#### Product:

- Added `siteId` parameter to the fetch team members API call, which was failing during team creation due to the missing parameter.

## v2.0.0

#### Product:

- Fixed an issue where policy order updates were failing silently, causing Terraform drift and potential resources to be created with incorrect order values.

## v1.1.10

#### Product:

- Added `StartDay` and `EndDay` configuration for the Notification Policy resource.

## v1.1.9

#### Resources:

Implemented Jira Service Management Service Resource
## v1.1.8

#### Product:

- Add `delete_default_actions` attribute in the API Integration resource. Fix Order attribute problem on Notification Policy and Alert Policy resources. Handle external deletion of resources by setting their state to Deleted on Read operations. This ensures that the provider can handle resources that have been deleted outside of Terraform, preventing state inconsistencies.
## v1.1.7

#### Product:

- Bug fix `delete_default_resources` attribute in the Team resource. List Schedules in paginated manner to find the default schedule and delete it if `delete_default_resources` is set to true. This ensures that the default schedule is removed when the team is created with this attribute set to true.
## v1.1.6

#### Product:

- Added support for the `delete_default_resources` attribute in the Team resource. This allows users to remove the default escalation and schedule for newly created teams. Be cautious, as this also changes the team routing rule to None, requiring you to define a routing rule separately.


## v1.1.5

#### Product:

- Fixed an issue where the "field" attribute of an Integration Action's Conditions attribute had an invalid validator, causing Terraform not to accept valid values.

## v1.1.4

#### Product:

- Fixed an issue where the api_key value was being removed from the state file (where it was previously present) after consecutive terraform apply runs.
  - This does not affect the api_key field in the resource, which is still only available after Create operations. Reading an existing integration will not return this field.

## v1.1.3

#### Product:

- Fixed an issue where the users were unable to create global alert policies.

## v1.1.2

#### Product:

- Fixed an issue where notification policy resources that don't specify the "not" parameter in the conditions clause caused an inconsistency error after applying. [JSDCLOUD-16983](https://jira.atlassian.com/browse/JSDCLOUD-16983)

## v1.1.1

#### Resources:

Implemented Integration Action Resource
Implemented Heartbeat Resource
Implemented Maintenance Resource
Implemented Notification Policy Resource

#### Product:
Added API Key field for API Integration Resource. **This field is only available after Create operations. Reading an existing integration will not return this field.**

## v1.1.0

#### Product:

- Added Compass Operations Support

#### Resources:

- Implemented Custom Role resource 
- Implemented Alert Policy resource 
- Implemented User Contact resource

## v1.0.3

#### Resources:

- Implemented Notification Rule Resource
- Implemented Routing Rule Resource
- Updated documentation for existing resources

## v1.0.2

### FIXES:

- [JSDCLOUD-16292](https://jira.atlassian.com/browse/JSDCLOUD-16292): Added a workaround for Date-Time Format Mismatch between OPS API and Terraform Provider
- Corrected wrong parameter name (username -> email_address) in the example provider configuration
- Provide a more descriptive error message an API request repeatedly fails, instead of only providing the retry count

## v1.0.1

### FIXES:

- Fixed a race condition issue due to consequent requests sent by the same HTTP client effecting each other.
- Fixed typos in schedule and schedule rotation import scripts

## v1.0.0

### FEATURES:

Initial Release

#### Resources:

- Implemented Team Resource
- Implemented Schedule Resource
- Implemented Schedule Rotation Resource
- Implemented Escalation Resource
- Implemented Integration Resources

#### Data Sources:

- Implemented Team Data Source
- Implemented Schedule Data Source
- Implemented User Data Source
