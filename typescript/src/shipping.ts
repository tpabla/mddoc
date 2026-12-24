/*md
# Shipping rates

Rates are flat on purpose: the carrier bills us per parcel, not by weight or value.
Free delivery is a promotion we pay for, so it never covers express.
*/

const FREE_THRESHOLD_CENTS = 5000;
const STANDARD_CENTS = 599;
const EXPRESS_CENTS = 1499;

/** Returns the shipping charge in cents for an order. */
export function shippingCost(subtotalCents: number, express: boolean): number {
  if (express) return EXPRESS_CENTS;
  return subtotalCents >= FREE_THRESHOLD_CENTS ? 0 : STANDARD_CENTS;
}
