package reachcheck

import (
	"fmt"

	"filippo.io/edwards25519/field"
)

func main() {
	e := new(field.Element)
	fmt.Printf("%v\n", e.Zero())
}
