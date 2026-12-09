// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package profiles_test

import (
	"fmt"

	"github.com/eclipse-aascw/aas-client3.2-golang/profiles"
)

// Check which functions a server supports, by the profiles which it announces
// (see description.GetSelfDescriptionProfiles). Here, the server announces
// the read profile of the Submodel Repository.
func ExampleFunctionsOf() {
	announced := []string{profiles.SubmodelRepositoryServiceSpecificationSSP002}

	supported := profiles.FunctionsOf(announced)
	fmt.Println(supported["submodelrepository.GetSubmodelByID"])
	fmt.Println(supported["submodelrepository.PutSubmodelByID"])
	// Output:
	// true
	// false
}
