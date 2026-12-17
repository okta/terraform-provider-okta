// Copyright 2025 - Present Okta, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package governance_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/okta/terraform-provider-okta/okta/acctest"
	"github.com/okta/terraform-provider-okta/okta/resources"
)

func TestAccDataSourceOktaCollectionAssignments_read(t *testing.T) {
	mgr := newFixtureManager("data-sources", resources.OktaGovernanceCollectionAssignments, t.Name())
	config := mgr.GetFixtures("datasource.tf", t)
	dataSourceName := fmt.Sprintf("data.%s.test", resources.OktaGovernanceCollectionAssignments)
	acctest.OktaResourceTest(t, resource.TestCase{
		PreCheck:                 acctest.AccPreCheck(t),
		ErrorCheck:               testAccErrorChecks(t),
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactoriesForTestAcc(t),
		CheckDestroy:             testAccCheckCollectionDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(dataSourceName, "collection_id", "okta_collection.test", "id"),
					resource.TestCheckResourceAttr(dataSourceName, "items.#", "1"),
					resource.TestCheckResourceAttr(dataSourceName, "items.0.actor", "API"),
					resource.TestCheckResourceAttr(dataSourceName, "items.0.assignment_type", "INDIVIDUAL"),
					resource.TestCheckResourceAttr(dataSourceName, "items.0.expiration_time", "2027-12-31T23:59:59Z"),
					resource.TestCheckResourceAttr(dataSourceName, "items.0.time_zone", "Asia/Kolkata"),
					// principal identifies who each assignment is for.
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.principal.external_id", "okta_user.test", "id"),
					resource.TestCheckResourceAttr(dataSourceName, "items.0.principal.type", "OKTA_USER"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.principal_profile.id", "okta_user.test", "id"),
					resource.TestCheckResourceAttrPair(dataSourceName, "items.0.principal_profile.login", "okta_user.test", "login"),
				),
			},
		},
	})
}
