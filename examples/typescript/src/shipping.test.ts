import { describe, expect, test } from "vitest";
import { shippingCost } from "./shipping";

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

describe("standard delivery", () => {
  test.each([
    { name: "empty order pays standard", subtotal: 0, want: 599 },
    { name: "one cent below $50 pays", subtotal: 4999, want: 599 },
    { name: "exactly $50 is free", subtotal: 5000, want: 0 },
    { name: "well above $50 is free", subtotal: 20000, want: 0 },
  ])("$name (subtotal=$subtotal, want=$want)", ({ subtotal, want }) => {
    expect(shippingCost(subtotal, false)).toBe(want);
  });
});

describe("express delivery", () => {
  test.each([
    { name: "charged below $50", subtotal: 1000, want: 1499 },
    { name: "still charged above $50", subtotal: 20000, want: 1499 },
  ])("$name (subtotal=$subtotal, want=$want)", ({ subtotal, want }) => {
    expect(shippingCost(subtotal, true)).toBe(want);
  });
});
