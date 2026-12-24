package shipping_test

import (
	"strconv"
	"testing"

	"github.com/tpabla/mddoc/examples/go/shipping"
)

/*md
# Feature: Shipping cost

What a customer pays for delivery, in cents.

```mermaid
flowchart LR
    A[Order] --> B{Express?}
    B -->|yes| C[Flat express rate]
    B -->|no| D{Large order?}
    D -->|yes| E[Free]
    D -->|no| F[Standard rate]
```
*/

func TestShippingCost(t *testing.T) {
	tests := []struct {
		name     string
		subtotal int
		express  bool
		want     int
	}{
		{"standard: empty order pays the standard rate", 0, false, 599},
		{"standard: one cent below $50 still pays", 4999, false, 599},
		{"standard: exactly $50 is free", 5000, false, 0},
		{"standard: well above $50 is free", 20000, false, 0},
		{"express: charged below $50", 1000, true, 1499},
		{"express: still charged above $50", 20000, true, 1499},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Attr("subtotal", strconv.Itoa(tt.subtotal))
			t.Attr("express", strconv.FormatBool(tt.express))
			t.Attr("want", strconv.Itoa(tt.want))

			if got := shipping.Cost(tt.subtotal, tt.express); got != tt.want {
				t.Errorf("Cost() = %d, want %d", got, tt.want)
			}
		})
	}
}
