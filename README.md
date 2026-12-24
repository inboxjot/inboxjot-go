![Inboxjot](https://inboxjot.com/og.png)

<p align="center">The official Go SDK for the Inboxjot email API. <br />Email for builders and their agents.</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/inboxjot/inboxjot-go"><img src="https://inboxjot.com/badges/go.svg?v=2" alt="Go Reference" height="24" /></a>
  <a href="./LICENSE"><img src="https://inboxjot.com/badges/license.svg?v=2" alt="License" height="24" /></a>
  <a href="https://inboxjot.com/docs"><img src="https://inboxjot.com/badges/docs.svg?v=2" alt="Docs" height="24" /></a>
</p>

Send and receive email, manage contacts, campaigns, templates and domains, and verify webhooks from your Go app. The SDK uses only the standard library and needs Go 1.24 or later.

### Quick Start

```sh
go get github.com/inboxjot/inboxjot-go
```

```go
client := inboxjot.NewClient("ibx_...")

email, err := client.Emails.Send(ctx, inboxjot.SendEmailParams{
  From:    "Acme <hi@acme.dev>",
  To:      []string{"jane@example.com"},
  Subject: "Welcome",
  HTML:    "<p>Hi Jane</p>",
})
```

`NewClient("")` reads `INBOXJOT_API_KEY` from the environment. The options are `WithBaseURL`, `WithHTTPClient`, `WithTimeout` and `WithMaxRetries`.

### Resources

```go
client.Emails.Batch(ctx, []inboxjot.BatchEmailParams{{From: from, To: []string{"a@example.com"}, Subject: subject, HTML: html}})
client.Emails.List(ctx, inboxjot.ListEmailsParams{Source: inboxjot.SourceAPI, PerPage: 50})

client.Contacts.Create(ctx, inboxjot.CreateContactParams{Email: "jane@example.com", FirstName: inboxjot.Value("Jane")})
client.Contacts.Update(ctx, "jane@example.com", inboxjot.UpdateContactParams{LastName: inboxjot.Null[string]()})
client.Contacts.Erase(ctx, inboxjot.EraseContactParams{Email: "jane@example.com"})
client.Contacts.ListEvents(ctx, "jane@example.com", inboxjot.ListContactEventsParams{Event: "order.completed"})
client.Events.Send(ctx, inboxjot.SendEventParams{Event: "signed_up", Email: "jane@example.com"})

client.Campaigns.Send(ctx, "cmp_...", inboxjot.SendCampaignParams{ScheduledAt: time.Now().Add(24 * time.Hour)})
client.Campaigns.Send(ctx, "cmp_...", inboxjot.SendCampaignParams{Gradual: &inboxjot.GradualSendParams{FirstDay: 500, Growth: inboxjot.Growth150}})
client.Campaigns.Send(ctx, "cmp_...", inboxjot.SendCampaignParams{LocalScheduledAt: "2026-10-22T09:00", SendInContactTimeZone: true, TimeZone: "America/New_York"})
client.Campaigns.Update(ctx, "cmp_...", inboxjot.CampaignParams{UTM: inboxjot.Value(inboxjot.UTMParams{Campaign: "spring_sale"}), ABTest: inboxjot.Null[inboxjot.ABTestParams]()})
client.Campaigns.ListVersions(ctx, "cmp_...", inboxjot.ListVersionsParams{}, inboxjot.WithVariant(inboxjot.VariantB))
client.Campaigns.SendTest(ctx, "cmp_...", inboxjot.SendTestCampaignParams{To: []string{"jane@example.com"}, Variant: inboxjot.VariantB})
client.Campaigns.Pause(ctx, "cmp_...")
client.Campaigns.PickABTestWinner(ctx, "cmp_...", inboxjot.PickABTestWinnerParams{Variant: inboxjot.VariantB})
client.Automations.UpdateStatus(ctx, "aut_...", inboxjot.UpdateAutomationStatusParams{Status: inboxjot.AutomationOn})
client.Automations.Update(ctx, "aut_...", inboxjot.UpdateAutomationParams{Name: inboxjot.Value("Welcome")})
client.Templates.Publish(ctx, "tpl_...")
client.Segments.AddMembers(ctx, "seg_...", inboxjot.AddSegmentMembersParams{ContactIDs: []string{"con_..."}})

client.Suppressions.Create(ctx, inboxjot.CreateSuppressionsParams{Emails: []string{"jane@example.com"}})
client.BlockedPatterns.Create(ctx, inboxjot.CreateBlockedPatternParams{Pattern: "*@example.com"})
client.Stats.Get(ctx, inboxjot.GetStatsParams{From: "2026-11-01", To: "2026-11-30", DomainIDs: []string{"dom_..."}})
client.Logs.List(ctx, inboxjot.ListLogsParams{Outcome: inboxjot.LogFailed})
client.Emails.ListEvents(ctx, "eml_...")
client.Exports.Create(ctx, inboxjot.CreateExportParams{Kind: inboxjot.ExportContacts})
client.APIKeys.List(ctx, inboxjot.ListAPIKeysParams{Query: "production"})
client.APIKeys.Create(ctx, inboxjot.CreateAPIKeyParams{Name: "Production", Permission: inboxjot.PermissionSending, ExpiresIn: "90d"})
client.APIKeys.Roll(ctx, "api_...", inboxjot.RollAPIKeyParams{OldKeyExpiresIn: "24h"})
client.APIKeys.Delete(ctx, "api_...")
client.Webhooks.SendTest(ctx, "whk_...")
client.WebhookDeliveries.Replay(ctx, "whd_...")
```

Every method takes a `context.Context`, then path ids, then one params struct, then request options. `Contacts.Get`, `Update`, `Delete` and `ListEvents` take a contact id or the contact's email. Templates, topics and segments can have an `Alias`, such as `welcome-email`, that works anywhere their id does. In update params, `inboxjot.Value(v)` sets a field, `inboxjot.Null[T]()` clears it, and a field you leave out does not change. A filter that takes several values, such as `Status` in `Campaigns.List` or `DomainIDs` in `Stats.Get`, is a slice. In `SendCampaignParams`, `LocalScheduledAt` is a local time without an offset for a send in each contact's time zone, and it wins over `ScheduledAt`. The campaign version methods take `inboxjot.WithVariant(inboxjot.VariantB)` to work on Variant B of an A/B test. `APIKeys.Create`, `APIKeys.Roll`, `Webhooks.Create` and `Webhooks.RotateSecret` return a secret and take no idempotency key, so they return an error when you pass one.

An image that is already online goes straight into the content as `<img src="https://…">`. To host a PNG, JPEG or GIF of up to 5 MB on Inboxjot, upload it:

```go
file, _ := os.ReadFile("logo.png")
image, err := client.Images.Upload(ctx, inboxjot.UploadImageParams{File: file, FileName: "logo.png"})
```

`Upload` runs three steps. To send the file yourself, call `Images.CreateUploadURL`, `PUT` the file to the `UploadURL`, then call `Images.Add` with the `Key`.

To import contacts from a CSV file, call `ContactImports.CreateUploadURL`, `PUT` the file to the `UploadURL`, then call `ContactImports.Create` with the `Key` as `FileKey`. `ContactImports.List`, `ContactProperties.List` and `Exports.List` have no pages and return a slice.

The client covers the whole public API: `Emails`, `Contacts`, `ContactImports`, `ContactProperties`, `Events`, `Campaigns`, `Automations`, `Templates`, `Domains`, `Images`, `Segments`, `Topics`, `Brands`, `Suppressions`, `BlockedPatterns`, `Webhooks`, `WebhookDeliveries`, `Inboxes`, `Messages`, `Threads`, `APIKeys`, `Logs`, `Stats` and `Exports`. The [API reference](https://inboxjot.com/docs) lists every endpoint and field.

### Receive Email

An inbox takes mail at an address and sends each message to a webhook, keeps it for the API, or forwards it to another address:

```go
inbox, err := client.Inboxes.Create(ctx, inboxjot.CreateInboxParams{
  Name:              "Support",
  LocalPart:         "support",
  DomainID:          "dom_...",
  Destination:       inboxjot.DestinationWebhook,
  WebhookEndpointID: "whk_...",
})

client.Inboxes.SendTest(ctx, inbox.ID)
client.Inboxes.Stats(ctx, inboxjot.InboundStatsParams{From: "2026-11-01", To: "2026-11-30"})
```

Leave out `DomainID` to use the shared address. A `forward` inbox waits until someone at `ForwardTo` clicks the confirmation link, and `ResendForwardingLink` sends that link again.

```go
page, err := client.Messages.List(ctx, inboxjot.ListMessagesParams{InboxID: inbox.ID, Status: []inboxjot.MessageStatus{inboxjot.MessageHeld}})
message, err := client.Messages.Get(ctx, "msg_...")

client.Messages.Update(ctx, message.ID, inboxjot.UpdateMessageParams{AddTags: []string{"billing"}})
client.Messages.Reply(ctx, message.ID, inboxjot.ReplyMessageParams{From: "Acme <support@acme.dev>", Text: "Thanks, we are on it."})
client.Messages.CreateNote(ctx, message.ID, inboxjot.MessageNoteParams{Body: "Refund approved."})
```

A thread groups the messages of one conversation, received and sent:

```go
threads, err := client.Threads.List(ctx, inboxjot.ListThreadsParams{InboxID: inbox.ID})
thread, err := client.Threads.Get(ctx, "thr_...")
```

`Messages.GetRaw` and `Messages.GetAttachment` return a `DownloadLink` whose `URL` works for 10 minutes. The client returns the link and does not download the file.

### Pagination

Lists page with a cursor. Pass `NextCursor` back as `After`. It is `nil` on the last page.

```go
params := inboxjot.ListContactsParams{PerPage: 100}
for {
  page, err := client.Contacts.List(ctx, params)
  if err != nil || page.NextCursor == nil {
    break
  }
  params.After = *page.NextCursor
}
```

### Idempotency and Retries

Pass an idempotency key as a request option:

```go
client.Emails.Send(ctx, email, inboxjot.WithIdempotencyKey("welcome-"+userID))
```

The client retries with exponential backoff and honors `Retry-After`. A `429` always retries. A `5xx`, a timeout or a network error retries only for a `GET`, a `DELETE` or a request with an idempotency key, so an email is never sent twice. A `Retry-After` over 60 seconds, such as the daily sending limit, goes straight to the caller. `Images.Upload` refuses an idempotency key, because each attempt gets a new upload URL.

### Errors

An API error is an `*inboxjot.Error` with a typed `Name`, plus `Status`, `Message`, `Errors` and `RequestID`. A network error or timeout is an `*inboxjot.ConnectionError`.

```go
var apiErr *inboxjot.Error
if errors.As(err, &apiErr) && apiErr.Name == inboxjot.ErrNotFound {
  // ...
}
```

### Verify Webhooks

Inboxjot signs webhooks with the [Standard Webhooks](https://www.standardwebhooks.com) spec. Verify the raw body before you parse it:

```go
func handle(w http.ResponseWriter, r *http.Request) {
  payload, _ := io.ReadAll(r.Body)
  event, err := webhook.Verify(payload, r.Header, os.Getenv("INBOXJOT_WEBHOOK_SECRET"))
  if err != nil {
    http.Error(w, "invalid signature", http.StatusBadRequest)
    return
  }
  if event.Type == webhook.EmailBounced {
    log.Println(event.Email.EmailID, event.Email.Bounce.Type)
  }
}
```

An `email.received` event, and an `email.held` event for a message held as spam or a virus, fill `event.Received` with the message id, sender, recipients and attachment details. Call `client.Messages.Get` for the body.

The other event families fill their own field: `contact.subscribed`, `contact.unsubscribed`, `contact.topic.subscribed` and `contact.topic.unsubscribed` fill `event.Subscription`, `campaign.sent` fills `event.Campaign`, `suppression.created` and `suppression.deleted` fill `event.Suppression`, and `domain.verified` and `domain.failed` fill `event.Domain`. An event type that the SDK does not know keeps only `event.Data`, so ignore it.

A bad signature, a missing header or a timestamp more than 5 minutes off returns an error.

### Contributing

Run `gofmt -l .`, `go vet ./...` and `go test -race ./...` before you open a pull request.

### License

[MIT](./LICENSE) &copy; [Arik Chakma](https://x.com/imarikchakma)
