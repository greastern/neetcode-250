# Design: Shipment Notifications v1

*Author: a well-meaning teammate · Status: requesting approval*

## Summary
When a shipment changes status we notify the customer by email, SMS and webhook. Expected volume: 5M status changes a day, peaking at 10× during the morning dispatch window.

## Design
1. The `PATCH /shipments/{id}/status` handler updates the database, then **synchronously** calls the Email, SMS and Webhook providers before returning 200 to the dispatcher's scanner.
2. If any provider call fails, the handler returns 500 so the scanner retries the whole request.
3. Customer preferences (which channels, quiet hours) are read from the main Postgres primary on every request.
4. Webhook URLs are customer-supplied; we call them with the same HTTP client and a 30-second timeout.
5. To avoid duplicate notifications, we keep a `sent` flag in an in-memory map on each API server.
6. We'll add monitoring after launch.

## Rollout
Ship to all customers on Monday.

---
*Exercise SD-37: write the review. Rank the top 5 risks by impact, say what you'd ask the author, propose the smallest set of changes you'd need before approving, and keep the tone one a teammate would thank you for.*
