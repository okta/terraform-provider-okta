# Lists every agent pool in the org. Takes no arguments; the org must have at least one agent pool
# (pools are provisioned out-of-band by installing a directory agent).
data "okta_agent_pool" "test" {
}
