package shipping

/*md
# Shipping rates

Rates are flat on purpose: the carrier bills us per parcel, not by weight or value.
Free delivery is a promotion we pay for, so it never covers express.
*/

const (
	freeThresholdCents = 5000
	standardCents      = 599
	expressCents       = 1499
)

// Cost returns the shipping charge in cents for an order.
func Cost(subtotalCents int, express bool) int {
	if express {
		return expressCents
	}
	if subtotalCents >= freeThresholdCents {
		return 0
	}
	return standardCents
}
