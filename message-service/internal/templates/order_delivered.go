package templates

import (
	"fmt"
	"html"
	"strings"
)

func OrderDeliveredTemplate(
	name string,
	orderID string,
	totalAmount string,
	status string,
	shippingAddress string,
	sellerSummary string,
	invoiceItemsHTML string,
) string {
	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;padding:24px;background:#f6f7fb;font-family:system-ui,-apple-system,Segoe UI,Roboto,Arial,sans-serif;color:#1f2937;">
    <div style="max-width:760px;margin:0 auto;background:#ffffff;border:1px solid #e5e7eb;border-radius:12px;padding:24px;">
      <div style="display:flex;justify-content:space-between;gap:16px;align-items:flex-start;border-bottom:1px solid #e5e7eb;padding-bottom:16px;margin-bottom:18px;">
        <div>
          <div style="font-size:12px;letter-spacing:.08em;text-transform:uppercase;color:#16a34a;font-weight:700;">Delivery Invoice</div>
          <h2 style="margin:6px 0 0;font-size:24px;color:#111827;">Order delivered</h2>
        </div>
        <div style="text-align:right;font-size:13px;color:#4b5563;">
          <div><strong>Order ID:</strong> #%s</div>
          <div><strong>Status:</strong> %s</div>
        </div>
      </div>

      <p style="margin:0 0 16px;line-height:1.5;">Hi %s, your order has been delivered successfully. Please find the final order invoice details below.</p>

      <table style="width:100%%;border-collapse:collapse;margin:0 0 18px;">
        <tr>
          <td style="vertical-align:top;width:50%%;padding:12px;background:#f9fafb;border:1px solid #e5e7eb;">
            <div style="font-size:12px;color:#6b7280;text-transform:uppercase;font-weight:700;margin-bottom:6px;">Buyer / Shipping Address</div>
            <div style="line-height:1.55;">%s</div>
          </td>
          <td style="vertical-align:top;width:50%%;padding:12px;background:#f9fafb;border:1px solid #e5e7eb;">
            <div style="font-size:12px;color:#6b7280;text-transform:uppercase;font-weight:700;margin-bottom:6px;">Seller Suborders</div>
            <div style="line-height:1.55;white-space:pre-wrap;">%s</div>
          </td>
        </tr>
      </table>

      <table style="width:100%%;border-collapse:collapse;border:1px solid #e5e7eb;font-size:14px;">
        <thead>
          <tr style="background:#f3f4f6;color:#374151;">
            <th style="padding:10px;text-align:left;border-bottom:1px solid #e5e7eb;">Product</th>
            <th style="padding:10px;text-align:left;border-bottom:1px solid #e5e7eb;">Seller</th>
            <th style="padding:10px;text-align:center;border-bottom:1px solid #e5e7eb;">Qty</th>
            <th style="padding:10px;text-align:right;border-bottom:1px solid #e5e7eb;">Price</th>
            <th style="padding:10px;text-align:right;border-bottom:1px solid #e5e7eb;">Subtotal</th>
          </tr>
        </thead>
        <tbody>
          %s
        </tbody>
      </table>

      <div style="text-align:right;margin-top:16px;font-size:16px;">
        <span style="color:#6b7280;">Grand Total:</span>
        <strong style="color:#111827;">INR %s</strong>
      </div>

      <p style="margin:18px 0 0;color:#6b7280;font-size:12px;">Thanks,<br/>Wits Innovation Lab</p>
    </div>
  </body>
</html>`,
		html.EscapeString(orderID),
		html.EscapeString(status),
		html.EscapeString(name),
		html.EscapeString(shippingAddress),
		html.EscapeString(strings.TrimSpace(sellerSummary)),
		invoiceItemsHTML,
		html.EscapeString(totalAmount),
	)
}
