package okta4aa_test

import (
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// checkEveryListItem checks that a list data source returned at least one item and that every item
// has attr = want. Used on filtered reads to prove the API applied the filter (an ignored filter
// would return non-matching items too).
func checkEveryListItem(name, attr, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("%s not found in state", name)
		}
		n, err := strconv.Atoi(rs.Primary.Attributes["items.#"])
		if err != nil {
			return fmt.Errorf("%s: items.# = %q", name, rs.Primary.Attributes["items.#"])
		}
		if n == 0 {
			return fmt.Errorf("%s: no items", name)
		}
		for i := 0; i < n; i++ {
			if got := rs.Primary.Attributes[fmt.Sprintf("items.%d.%s", i, attr)]; got != want {
				return fmt.Errorf("%s: items.%d.%s = %q, want %q", name, i, attr, got, want)
			}
		}
		return nil
	}
}
