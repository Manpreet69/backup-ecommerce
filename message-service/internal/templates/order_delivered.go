package templates

import "fmt"

func OrderDeliveredTemplate(
	name string,
	orderID string,
	totalAmount string,
	itemsSummary string,
) string {
	return fmt.Sprintf(`<!doctype html>
<html>
  <body style="margin:0;padding:24px;background:#f6f7fb;font-family:system-ui,-apple-system,Segoe UI,Roboto,Arial,sans-serif;color:#1f2937;">
    <div style="max-width:640px;margin:0 auto;background:#ffffff;border:1px solid #e5e7eb;border-radius:12px;padding:24px;">
      <h2 style="margin:0 0 12px;font-size:22px;color:#111827;">Order delivered</h2>
      <p style="margin:0 0 12px;line-height:1.5;">Hi %s, your order #%s has been delivered successfully.</p>
      <p style="margin:0 0 16px;line-height:1.5;">Final invoice amount: <strong>INR %s</strong></p>
      <pre style="white-space:pre-wrap;background:#f3f4f6;border-radius:8px;padding:12px;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:13px;">%s</pre>
      <p style="margin:18px 0 0;color:#6b7280;font-size:12px;">Thanks,<br/>Wits Innovation Lab</p>
    </div>
  </body>
</html>`, name, orderID, totalAmount, itemsSummary)
}
