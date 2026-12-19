package inboxjot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type route struct {
	method string
	path   string
	query  string
	body   string
	call   func(context.Context, *Client) error
}

func ignore[T any](_ *T, err error) error {
	return err
}

func checkRoutes(t *testing.T, routes []route) {
	t.Helper()

	client, requests := startServer(t, func(_ int, w http.ResponseWriter, _ *http.Request) {
		reply(w, 200, `{}`)
	})

	for i, want := range routes {
		err := want.call(context.Background(), client)
		if err != nil {
			t.Fatalf("%s %s: %v", want.method, want.path, err)
		}

		got := requests()[i]
		if got.method != want.method || got.path != want.path || got.query != want.query || got.body != want.body {
			t.Fatalf("got %s %s?%s %s, want %s %s?%s %s", got.method, got.path, got.query, got.body, want.method, want.path, want.query, want.body)
		}
	}
}

func decode[T any](t *testing.T, body string) T {
	t.Helper()

	var value T
	err := json.Unmarshal([]byte(body), &value)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

var testTime = time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)

func TestCampaignRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/campaigns", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.List(ctx, ListCampaignsParams{}))
		}},
		{method: "GET", path: "/v1/campaigns", query: "after=cur_1&direction=asc&per_page=5&query=launch&sort=name&status=draft%2Csent", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.List(ctx, ListCampaignsParams{Query: "launch", Status: []CampaignStatus{CampaignDraft, CampaignSent}, Sort: "name", Direction: "asc", After: "cur_1", PerPage: 5}))
		}},
		{method: "POST", path: "/v1/campaigns", body: `{"name":"Launch","reply_to":null,"preheader":"","include_segment_ids":[]}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.Create(ctx, CampaignParams{Name: Value("Launch"), ReplyTo: Null[string](), Preheader: Value(""), IncludeSegmentIDs: []string{}}))
		}},
		{method: "GET", path: "/v1/campaigns/cmp_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.Get(ctx, "cmp_1"))
		}},
		{method: "PATCH", path: "/v1/campaigns/cmp_1", body: `{"template_id":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.Update(ctx, "cmp_1", CampaignParams{TemplateID: Null[string]()}))
		}},
		{method: "DELETE", path: "/v1/campaigns/cmp_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.Delete(ctx, "cmp_1"))
		}},
		{method: "POST", path: "/v1/campaigns/cmp_1/send", body: `{}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.Send(ctx, "cmp_1", SendCampaignParams{}))
		}},
		{method: "POST", path: "/v1/campaigns/cmp_1/send", body: `{"scheduled_at":"2026-10-20T09:00:00Z"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.Send(ctx, "cmp_1", SendCampaignParams{ScheduledAt: testTime}))
		}},
		{method: "POST", path: "/v1/campaigns/cmp_1/cancel", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.Cancel(ctx, "cmp_1"))
		}},
		{method: "POST", path: "/v1/campaigns/cmp_1/test", body: `{"to":["jane@acme.dev"]}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.SendTest(ctx, "cmp_1", SendTestCampaignParams{To: []string{"jane@acme.dev"}}))
		}},
		{method: "POST", path: "/v1/campaigns/cmp_1/test", body: `{"to":["jane@acme.dev"],"variant":"b"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.SendTest(ctx, "cmp_1", SendTestCampaignParams{To: []string{"jane@acme.dev"}, Variant: VariantB}))
		}},
		{method: "GET", path: "/v1/campaigns/cmp_1/versions", query: "filter=saved&per_page=5", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.ListVersions(ctx, "cmp_1", ListVersionsParams{Filter: "saved", PerPage: 5}))
		}},
		{method: "POST", path: "/v1/campaigns/cmp_1/versions", body: `{"name":"First"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.CreateVersion(ctx, "cmp_1", CreateVersionParams{Name: "First"}))
		}},
		{method: "GET", path: "/v1/campaigns/cmp_1/versions/ver_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.GetVersion(ctx, "cmp_1", "ver_1"))
		}},
		{method: "PATCH", path: "/v1/campaigns/cmp_1/versions/ver_1", body: `{"name":"Second"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.UpdateVersion(ctx, "cmp_1", "ver_1", UpdateVersionParams{Name: Value("Second")}))
		}},
		{method: "PATCH", path: "/v1/campaigns/cmp_1/versions/ver_1", body: `{"name":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.UpdateVersion(ctx, "cmp_1", "ver_1", UpdateVersionParams{}))
		}},
		{method: "POST", path: "/v1/campaigns/cmp_1/versions/ver_1/restore", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Campaigns.RestoreVersion(ctx, "cmp_1", "ver_1"))
		}},
	})
}

func TestTemplateRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/templates", query: "before=cur_1&query=welcome&sort=updated", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.List(ctx, ListTemplatesParams{Query: "welcome", Sort: "updated", Before: "cur_1"}))
		}},
		{method: "POST", path: "/v1/templates", body: `{"name":"Welcome","alias":"welcome-email","reply_to":null,"starter_id":"welcome"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.Create(ctx, CreateTemplateParams{Name: "Welcome", Alias: Value("welcome-email"), ReplyTo: Null[string](), StarterID: "welcome"}))
		}},
		{method: "POST", path: "/v1/templates", body: `{"name":"Welcome","editor":"html","html":"Hi","text":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.Create(ctx, CreateTemplateParams{Name: "Welcome", Editor: EmailEditorHTML, HTML: Value("Hi"), Text: Null[string]()}))
		}},
		{method: "GET", path: "/v1/templates/tpl_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.Get(ctx, "tpl_1"))
		}},
		{method: "PATCH", path: "/v1/templates/tpl_1", body: `{"preheader":""}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.Update(ctx, "tpl_1", UpdateTemplateParams{Preheader: Value("")}))
		}},
		{method: "PATCH", path: "/v1/templates/welcome-email_v1.2", body: `{"alias":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.Update(ctx, "welcome-email_v1.2", UpdateTemplateParams{Alias: Null[string]()}))
		}},
		{method: "DELETE", path: "/v1/templates/tpl_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.Delete(ctx, "tpl_1"))
		}},
		{method: "POST", path: "/v1/templates/tpl_1/publish", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.Publish(ctx, "tpl_1"))
		}},
		{method: "GET", path: "/v1/templates/tpl_1/versions", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.ListVersions(ctx, "tpl_1", ListVersionsParams{}))
		}},
		{method: "POST", path: "/v1/templates/tpl_1/versions", body: `{"name":"First"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.CreateVersion(ctx, "tpl_1", CreateVersionParams{Name: "First"}))
		}},
		{method: "GET", path: "/v1/templates/tpl_1/versions/ver_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.GetVersion(ctx, "tpl_1", "ver_1"))
		}},
		{method: "PATCH", path: "/v1/templates/tpl_1/versions/ver_1", body: `{"name":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.UpdateVersion(ctx, "tpl_1", "ver_1", UpdateVersionParams{Name: Null[string]()}))
		}},
		{method: "POST", path: "/v1/templates/tpl_1/versions/ver_1/restore", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Templates.RestoreVersion(ctx, "tpl_1", "ver_1"))
		}},
	})
}

func TestDomainRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/domains", query: "after=cur_1&per_page=5", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Domains.List(ctx, PageParams{After: "cur_1", PerPage: 5}))
		}},
		{method: "POST", path: "/v1/domains", body: `{"name":"acme.dev","region":"us-east-1"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Domains.Create(ctx, CreateDomainParams{Name: "acme.dev", Region: "us-east-1"}))
		}},
		{method: "GET", path: "/v1/domains/dom_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Domains.Get(ctx, "dom_1"))
		}},
		{method: "DELETE", path: "/v1/domains/dom_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Domains.Delete(ctx, "dom_1"))
		}},
		{method: "POST", path: "/v1/domains/dom_1/verify", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Domains.Verify(ctx, "dom_1"))
		}},
	})
}

func TestImageRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/images", query: "direction=desc&query=logo&type=png", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Images.List(ctx, ListImagesParams{Query: "logo", Type: ImageTypePNG, Direction: "desc"}))
		}},
		{method: "POST", path: "/v1/images/presign", body: `{"content_type":"image/png","size":2048}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Images.CreateUploadURL(ctx, CreateUploadURLParams{ContentType: "image/png", Size: 2048}))
		}},
		{method: "POST", path: "/v1/images", body: `{"key":"uploads/a.png","file_name":"a.png"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Images.Add(ctx, AddImageParams{Key: "uploads/a.png", FileName: "a.png"}))
		}},
		{method: "POST", path: "/v1/images", body: `{"key":"uploads/a.png"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Images.Add(ctx, AddImageParams{Key: "uploads/a.png"}))
		}},
		{method: "GET", path: "/v1/images/img_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Images.Get(ctx, "img_1"))
		}},
		{method: "DELETE", path: "/v1/images/img_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Images.Delete(ctx, "img_1"))
		}},
	})
}

func TestSegmentRoutes(t *testing.T) {
	conditions := &SegmentConditions{Match: SegmentMatchAll, Rules: []SegmentRule{
		{Field: "plan", Operator: OperatorIs, Value: "pro"},
		{Field: "email", Operator: OperatorIsSet},
		{Field: "opened", Operator: OperatorAtLeast, Value: RuleWindow{Count: 2, Days: 30}},
	}}

	checkRoutes(t, []route{
		{method: "GET", path: "/v1/segments", query: "query=pro&sort=contacts&type=dynamic", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.List(ctx, ListSegmentsParams{Type: SegmentDynamic, Query: "pro", Sort: "contacts"}))
		}},
		{method: "POST", path: "/v1/segments", body: `{"name":"Pro","alias":"pro","type":"dynamic","conditions":{"match":"all","rules":[{"field":"plan","operator":"is","value":"pro"},{"field":"email","operator":"is_set"},{"field":"opened","operator":"at_least","value":{"count":2,"days":30}}]}}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.Create(ctx, CreateSegmentParams{Name: "Pro", Alias: Value("pro"), Type: SegmentDynamic, Conditions: conditions}))
		}},
		{method: "GET", path: "/v1/segments/seg_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.Get(ctx, "seg_1"))
		}},
		{method: "PATCH", path: "/v1/segments/seg_1", body: `{"description":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.Update(ctx, "seg_1", UpdateSegmentParams{Description: Null[string]()}))
		}},
		{method: "PATCH", path: "/v1/segments/pro", body: `{"alias":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.Update(ctx, "pro", UpdateSegmentParams{Alias: Null[string]()}))
		}},
		{method: "DELETE", path: "/v1/segments/seg_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.Delete(ctx, "seg_1"))
		}},
		{method: "GET", path: "/v1/segments/seg_1/members", query: "per_page=5&query=jane", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.ListMembers(ctx, "seg_1", ListSegmentMembersParams{Query: "jane", PerPage: 5}))
		}},
		{method: "POST", path: "/v1/segments/seg_1/members", body: `{"contact_ids":["con_1"]}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.AddMembers(ctx, "seg_1", AddSegmentMembersParams{ContactIDs: []string{"con_1"}}))
		}},
		{method: "DELETE", path: "/v1/segments/seg_1/members", body: `{"contact_ids":["con_1"]}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Segments.RemoveMembers(ctx, "seg_1", RemoveSegmentMembersParams{ContactIDs: []string{"con_1"}}))
		}},
	})
}

func TestTopicRoutes(t *testing.T) {
	enabled := false

	checkRoutes(t, []route{
		{method: "GET", path: "/v1/topics", query: "before=cur_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Topics.List(ctx, PageParams{Before: "cur_1"}))
		}},
		{method: "POST", path: "/v1/topics", body: `{"name":"News","alias":"product-updates","brand_id":"brd_1","default_subscribed":false,"visibility":"private"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Topics.Create(ctx, CreateTopicParams{Name: "News", Alias: Value("product-updates"), BrandID: "brd_1", DefaultSubscribed: &enabled, Visibility: TopicPrivate}))
		}},
		{method: "GET", path: "/v1/topics/top_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Topics.Get(ctx, "top_1"))
		}},
		{method: "PATCH", path: "/v1/topics/top_1", body: `{"sender_name":null,"redirect_url":"https://acme.dev"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Topics.Update(ctx, "top_1", UpdateTopicParams{SenderName: Null[string](), RedirectURL: Value("https://acme.dev")}))
		}},
		{method: "PATCH", path: "/v1/topics/product-updates", body: `{"alias":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Topics.Update(ctx, "product-updates", UpdateTopicParams{Alias: Null[string]()}))
		}},
		{method: "DELETE", path: "/v1/topics/top_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Topics.Delete(ctx, "top_1"))
		}},
	})
}

func TestBrandRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/brands", query: "after=cur_1&per_page=10", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Brands.List(ctx, PageParams{After: "cur_1", PerPage: 10}))
		}},
		{method: "POST", path: "/v1/brands", body: `{"name":"Acme"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Brands.Create(ctx, CreateBrandParams{Name: "Acme"}))
		}},
		{method: "GET", path: "/v1/brands/brd_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Brands.Get(ctx, "brd_1"))
		}},
		{method: "PATCH", path: "/v1/brands/brd_1", body: `{"name":"Acme Labs"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Brands.Update(ctx, "brd_1", UpdateBrandParams{Name: "Acme Labs"}))
		}},
		{method: "DELETE", path: "/v1/brands/brd_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Brands.Delete(ctx, "brd_1"))
		}},
	})
}

func TestWebhookRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/webhooks", query: "per_page=5", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Webhooks.List(ctx, PageParams{PerPage: 5}))
		}},
		{method: "POST", path: "/v1/webhooks", body: `{"name":"Bounces","url":"https://acme.dev/hook","events":["email.bounced"]}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Webhooks.Create(ctx, CreateWebhookParams{Name: "Bounces", URL: "https://acme.dev/hook", Events: []WebhookEventType{WebhookEmailBounced}}))
		}},
		{method: "GET", path: "/v1/webhooks/ep_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Webhooks.Get(ctx, "ep_1"))
		}},
		{method: "PATCH", path: "/v1/webhooks/ep_1", body: `{"events":[],"status":"disabled"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Webhooks.Update(ctx, "ep_1", UpdateWebhookParams{Events: []WebhookEventType{}, Status: EndpointDisabled}))
		}},
		{method: "DELETE", path: "/v1/webhooks/ep_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Webhooks.Delete(ctx, "ep_1"))
		}},
	})
}

func TestContactRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/contacts", query: "direction=asc&query=jane&segment_id=seg_1&sort=contact&status=pending", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.List(ctx, ListContactsParams{Query: "jane", Status: ContactPending, SegmentID: "seg_1", Sort: "contact", Direction: "asc"}))
		}},
		{method: "POST", path: "/v1/contacts", body: `{"email":"jane@acme.dev"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.Create(ctx, CreateContactParams{Email: "jane@acme.dev"}))
		}},
		{method: "GET", path: "/v1/contacts/con_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.Get(ctx, "con_1"))
		}},
		{method: "PATCH", path: "/v1/contacts/con_1", body: `{"notes":null}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.Update(ctx, "con_1", UpdateContactParams{Notes: Null[string]()}))
		}},
		{method: "DELETE", path: "/v1/contacts/con_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.Delete(ctx, "con_1"))
		}},
		{method: "POST", path: "/v1/contacts/erase", body: `{"email":"jane@acme.dev"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.Erase(ctx, EraseContactParams{Email: "jane@acme.dev"}))
		}},
		{method: "GET", path: "/v1/contacts/con_1/events", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.ListEvents(ctx, "con_1", ListContactEventsParams{}))
		}},
		{method: "GET", path: "/v1/contacts/jane@acme.dev/events", query: "after=cur_1&event=order.completed&per_page=5", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Contacts.ListEvents(ctx, "jane@acme.dev", ListContactEventsParams{Event: "order.completed", After: "cur_1", PerPage: 5}))
		}},
	})
}

func TestEmailRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/emails", query: "sent_before=2026-10-20T09%3A00%3A00Z&sort=to&status=sent%2Copened", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.List(ctx, ListEmailsParams{Status: []EmailStatus{EmailSent, EmailOpened}, SentBefore: testTime, Sort: "to"}))
		}},
		{method: "POST", path: "/v1/emails", body: `{"to":["jane@acme.dev"],"text":"Hi"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.Send(ctx, SendEmailParams{To: []string{"jane@acme.dev"}, Text: "Hi"}))
		}},
		{method: "POST", path: "/v1/emails/batch", body: `[{"to":["jane@acme.dev"],"text":"Hi"}]`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.Batch(ctx, []BatchEmailParams{{To: []string{"jane@acme.dev"}, Text: "Hi"}}))
		}},
		{method: "POST", path: "/v1/emails", body: `{"to":["jane@acme.dev"],"open_tracking":false}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.Send(ctx, SendEmailParams{To: []string{"jane@acme.dev"}, OpenTracking: Value(false)}))
		}},
		{method: "POST", path: "/v1/emails/batch", body: `[{"to":["jane@acme.dev"],"open_tracking":false,"click_tracking":true}]`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.Batch(ctx, []BatchEmailParams{{To: []string{"jane@acme.dev"}, OpenTracking: Value(false), ClickTracking: Value(true)}}))
		}},
		{method: "GET", path: "/v1/emails/em_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.Get(ctx, "em_1"))
		}},
		{method: "PATCH", path: "/v1/emails/em_1", body: `{"scheduled_at":"2026-10-20T09:00:00Z"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.Update(ctx, "em_1", UpdateEmailParams{ScheduledAt: testTime}))
		}},
		{method: "POST", path: "/v1/emails/em_1/cancel", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.Cancel(ctx, "em_1"))
		}},
		{method: "GET", path: "/v1/emails/em_1/attachments", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.ListAttachments(ctx, "em_1"))
		}},
		{method: "GET", path: "/v1/emails/em_1/attachments/att_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Emails.GetAttachment(ctx, "em_1", "att_1"))
		}},
	})
}

func TestEventRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "POST", path: "/v1/events", body: `{"event":"signed_up","email":"jane@acme.dev"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Events.Send(ctx, SendEventParams{Event: "signed_up", Email: "jane@acme.dev"}))
		}},
		{method: "POST", path: "/v1/events/batch", body: `[{"id":"evt_1","event":"signed_up","email":"jane@acme.dev","user_id":"usr_1"},{"event":"paid","user_id":"usr_1","occurred_at":"2026-11-14T09:30:00Z"}]`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Events.Batch(ctx, []SendEventParams{
				{ID: "evt_1", Event: "signed_up", Email: "jane@acme.dev", UserID: "usr_1"},
				{Event: "paid", UserID: "usr_1", OccurredAt: time.Date(2026, 11, 14, 9, 30, 0, 0, time.UTC)},
			}))
		}},
	})
}

func TestDeletesAndRetriesWithABody(t *testing.T) {
	client, requests := startServer(t, func(attempt int, w http.ResponseWriter, _ *http.Request) {
		if attempt == 1 {
			w.Header().Set("Retry-After", "0")
			reply(w, 503, `{"name":"service_unavailable","status":503,"message":"Down","errors":[],"request_id":null}`)
			return
		}

		reply(w, 200, `{"removed":1}`)
	})

	removed, err := client.Segments.RemoveMembers(context.Background(), "seg_1", RemoveSegmentMembersParams{ContactIDs: []string{"con_1"}})
	if err != nil || removed.Removed != 1 {
		t.Fatalf("remove = %+v, %v", removed, err)
	}

	got := requests()
	if len(got) != 2 || got[1].body != `{"contact_ids":["con_1"]}` || got[1].header.Get("Content-Type") != "application/json" {
		t.Fatalf("requests = %+v", got)
	}
}

func TestDecodesCampaigns(t *testing.T) {
	campaign := decode[Campaign](t, `{"id":"cmp_1","name":"Launch","status":"archived","from":"hi@acme.dev","reply_to":null,
		"subject":"Hi","preheader":"","html":null,"text":null,"template_id":null,"template":null,
		"include_segment_ids":["seg_1"],"include_segments":[{"id":"seg_1","name":"All"}],"exclude_segment_ids":[],"exclude_segments":[],
		"topic_id":"top_1","topic":null,"audience_count":null,"queued_count":0,"skipped_count":0,"paused_reason":"new_reason",
		"failure_reason":null,"scheduled_at":null,"started_at":"2026-10-10T09:00:00.000Z","completed_at":null,"warmup_next_limit":null,
		"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}`)
	if campaign.Status != "archived" || *campaign.PausedReason != "new_reason" || campaign.HTML != nil || campaign.Topic != nil ||
		campaign.ScheduledAt != nil || campaign.StartedAt == nil || campaign.IncludeSegments[0].Name != "All" {
		t.Fatalf("campaign = %+v", campaign)
	}

	page := decode[CampaignPage](t, `{"data":[{"id":"cmp_1","name":"Launch","status":"sent","subject":"Hi","include_segments":[],
		"exclude_segments":[],"topic":{"id":"top_1","name":"News"},"audience_count":10,"queued_count":10,"skipped_count":0,"paused_reason":null,
		"scheduled_at":null,"started_at":null,"completed_at":null,"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z",
		"stats":{"delivered":9,"opened":5,"clicked":2}},{"id":"cmp_2","stats":null}],"next_cursor":"cur_2","prev_cursor":null}`)
	if page.Data[0].Stats.Clicked != 2 || page.Data[1].Stats != nil || *page.NextCursor != "cur_2" || page.PrevCursor != nil {
		t.Fatalf("page = %+v", page)
	}

	queued := decode[QueuedIDs](t, `{"ids":["em_1"]}`)
	if queued.IDs[0] != "em_1" {
		t.Fatalf("queued = %+v", queued)
	}
}

func TestDecodesVersions(t *testing.T) {
	detail := decode[DocumentVersionDetail](t, `{"id":"ver_1","reason":"auto_save","name":null,
		"editors":[{"kind":"robot","id":"usr_1","name":"Riti"}],"from":"hi@acme.dev","reply_to":null,"subject":"Hi","preheader":"",
		"html":"<p>Hi</p>","text":"Hi","content":{"type":"doc"},"created_at":"2026-10-10T09:00:00.000Z"}`)
	if detail.Reason != "auto_save" || detail.Name != nil || detail.Editors[0].Kind != "robot" || detail.Content["type"] != "doc" || detail.CreatedAt.IsZero() {
		t.Fatalf("detail = %+v", detail)
	}

	page := decode[DocumentVersionPage](t, `{"data":[{"id":"ver_1","reason":"manual","name":"First","editors":[],"created_at":"2026-10-10T09:00:00.000Z"}],"total":1,"next_cursor":null,"prev_cursor":null}`)
	if page.Total != 1 || page.Data[0].Reason != VersionManual || *page.Data[0].Name != "First" {
		t.Fatalf("page = %+v", page)
	}
}

func TestDecodesTemplates(t *testing.T) {
	template := decode[TemplateDetail](t, `{"id":"tpl_1","name":"Welcome","alias":"welcome-email","from":"","reply_to":null,"subject":"","preheader":"","editor":"html","html":"","text":"","text_mode":"custom",
		"published_version_id":null,"has_unpublished_changes":true,"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}`)
	if *template.Alias != "welcome-email" || template.ReplyTo != nil || template.PublishedVersionID != nil || !template.HasUnpublishedChanges ||
		template.Editor != EmailEditorHTML || template.TextMode != TextModeCustom {
		t.Fatalf("template = %+v", template)
	}

	page := decode[TemplatePage](t, `{"data":[{"id":"tpl_1","name":"Welcome","alias":"welcome-email","from":"","subject":"","preheader":"","stats":{"sent":3,"opened":2,"clicked":1},
		"used_in":{"count":1,"first":{"id":"cmp_1","name":"Launch"}},"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"},
		{"id":"tpl_2","alias":null,"used_in":{"count":0,"first":null}}],"next_cursor":null,"prev_cursor":null}`)
	if *page.Data[0].Alias != "welcome-email" || page.Data[1].Alias != nil || page.Data[0].Stats.Sent != 3 || page.Data[0].UsedIn.First.Name != "Launch" || page.Data[1].UsedIn.First != nil {
		t.Fatalf("page = %+v", page)
	}
}

func TestDecodesDomains(t *testing.T) {
	domain := decode[Domain](t, `{"id":"dom_1","name":"acme.dev","mail_from_domain":"send.acme.dev","status":"paused",
		"records":[{"kind":"spf","type":"TXT","name":"acme.dev","value":"v=spf1","status":"pending"},{"kind":"return_path","type":"MX","name":"send","value":"mx","priority":10,"status":"verified"}],
		"region":"us-east-1","tls_policy":"opportunistic","receiving_enabled":false,"receiving_target":"","receiving_status":"not_started",
		"receiving_found_mx":null,"receiving_checked_at":null,"receiving_verified_at":null,"open_tracking":true,"click_tracking":false,
		"tracking_domain":null,"tracking_status":"expired","tracking_records":[],"tracking_verified_at":null,"mailing_address":null,"verified_at":null,
		"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z","sent_last_30_days":1,"bounced_last_30_days":0,"is_default":true,
		"receiving":{"host":"acme.dev","mx":"mx.inboxjot.com","shared_address":null},
		"warmup":{"enabled":false,"started_on":null,"day":null,"limit":null,"next_limit":null,"sent_today":0,"full_volume_on":null}}`)
	if domain.Status != "paused" || domain.TrackingStatus != "expired" || domain.Records[0].Kind != "spf" || domain.Records[0].Priority != nil ||
		*domain.Records[1].Priority != 10 || domain.VerifiedAt != nil || domain.Receiving.SharedAddress != nil || domain.Warmup.Day != nil {
		t.Fatalf("domain = %+v", domain)
	}

	page := decode[DomainPage](t, `{"data":[{"id":"dom_1","name":"acme.dev","status":"verified","pending_record_kinds":["dkim","future"],"region":"us-east-1",
		"is_default":true,"open_tracking":false,"click_tracking":false,"sent_last_30_days":0,"verified_at":"2026-10-10T09:00:00.000Z",
		"created_at":"2026-10-10T09:00:00.000Z"}],"next_cursor":null,"prev_cursor":null}`)
	if page.Data[0].PendingRecordKinds[1] != "future" || page.Data[0].VerifiedAt == nil {
		t.Fatalf("page = %+v", page)
	}
}

func TestImageStepsSendAnIdempotencyKey(t *testing.T) {
	client, requests := startUploadServer(t, 200)

	target, err := client.Images.CreateUploadURL(context.Background(), CreateUploadURLParams{ContentType: "image/png", Size: 11}, WithIdempotencyKey("key_1"))
	if err != nil {
		t.Fatal(err)
	}
	if target.Key != "uploads/a.png" || !strings.HasSuffix(target.UploadURL, "/r2/uploads/a.png?X-Amz-Signature=sig") {
		t.Fatalf("target = %+v", target)
	}

	image, err := client.Images.Add(context.Background(), AddImageParams{Key: target.Key}, WithIdempotencyKey("key_2"))
	if err != nil {
		t.Fatal(err)
	}
	if image.ID != "img_1" {
		t.Fatalf("image = %+v", image)
	}

	got := requests()
	if len(got) != 2 || got[0].header.Get("Idempotency-Key") != "key_1" || got[1].header.Get("Idempotency-Key") != "key_2" {
		t.Fatalf("requests = %+v", got)
	}
}

func TestDecodesImages(t *testing.T) {
	page := decode[ImagePage](t, `{"data":[{"id":"img_1","file_name":"a.png","url":null,"content_type":"image/webp","size_bytes":10,"width":1,"height":1,
		"creator_name":null,"created_at":"2026-10-10T09:00:00.000Z"}],"total":1,"next_cursor":null,"prev_cursor":null}`)
	if page.Total != 1 || page.Data[0].URL != nil || page.Data[0].ContentType != "image/webp" || page.Data[0].CreatorName != nil {
		t.Fatalf("page = %+v", page)
	}
}

var testPNG = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 1, 2, 3}

func startUploadServer(t *testing.T, uploadStatus int) (*Client, func() []recorded) {
	t.Helper()

	return startServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/images/presign":
			reply(w, 200, `{"upload_url":"http://`+r.Host+`/r2/uploads/a.png?X-Amz-Signature=sig","key":"uploads/a.png"}`)
		case "/r2/uploads/a.png":
			w.WriteHeader(uploadStatus)
		default:
			reply(w, 201, `{"id":"img_1","file_name":"a.png","url":"https://cdn/a.png","content_type":"image/png","size_bytes":11,"width":1,"height":1,"creator_name":null,"created_at":"2026-10-10T09:00:00.000Z"}`)
		}
	})
}

func TestUploadsImage(t *testing.T) {
	client, requests := startUploadServer(t, 200)

	image, err := client.Images.Upload(context.Background(), UploadImageParams{File: testPNG, FileName: "a.png"})
	if err != nil {
		t.Fatal(err)
	}
	if image.ID != "img_1" {
		t.Fatalf("image = %+v", image)
	}

	got := requests()
	if len(got) != 3 {
		t.Fatalf("got %d requests, want 3", len(got))
	}
	presign, upload, create := got[0], got[1], got[2]

	if presign.method != "POST" || presign.path != "/v1/images/presign" || presign.body != `{"content_type":"image/png","size":11}` {
		t.Fatalf("presign = %s %s %s", presign.method, presign.path, presign.body)
	}
	if upload.method != "PUT" || upload.path != "/r2/uploads/a.png" || upload.query != "X-Amz-Signature=sig" || upload.body != string(testPNG) {
		t.Fatalf("upload = %s %s?%s %q", upload.method, upload.path, upload.query, upload.body)
	}
	if upload.header.Get("Content-Type") != "image/png" || upload.header.Get("Authorization") != "" {
		t.Fatalf("upload headers = %v", upload.header)
	}
	if create.method != "POST" || create.path != "/v1/images" || create.body != `{"key":"uploads/a.png","file_name":"a.png"}` {
		t.Fatalf("create = %s %s %s", create.method, create.path, create.body)
	}
	for _, request := range got {
		if request.header.Get("Idempotency-Key") != "" {
			t.Fatalf("%s %s sent an idempotency key", request.method, request.path)
		}
	}
}

func TestUploadDetectsContentType(t *testing.T) {
	cases := []struct {
		file []byte
		want string
	}{
		{[]byte{0xff, 0xd8, 0xff, 0xe0}, `{"content_type":"image/jpeg","size":4}`},
		{[]byte("GIF89a"), `{"content_type":"image/gif","size":6}`},
	}

	for _, tc := range cases {
		client, requests := startUploadServer(t, 200)

		_, err := client.Images.Upload(context.Background(), UploadImageParams{File: tc.file})
		if err != nil {
			t.Fatal(err)
		}

		got := requests()
		if got[0].body != tc.want || got[2].body != `{"key":"uploads/a.png"}` {
			t.Fatalf("presign = %s, create = %s", got[0].body, got[2].body)
		}
	}
}

func TestUploadRefusesIdempotencyKey(t *testing.T) {
	client, requests := startUploadServer(t, 200)

	_, err := client.Images.Upload(context.Background(), UploadImageParams{File: testPNG}, WithIdempotencyKey("key_1"))
	if err == nil || err.Error() != "inboxjot: image uploads do not support an idempotency key" {
		t.Fatalf("err = %v", err)
	}
	if len(requests()) != 0 {
		t.Fatalf("sent %d requests", len(requests()))
	}
}

func TestUploadRefusesNonImage(t *testing.T) {
	client, requests := startUploadServer(t, 200)

	_, err := client.Images.Upload(context.Background(), UploadImageParams{File: []byte("hello")})
	if err == nil || err.Error() != "inboxjot: the image must be a PNG, JPEG or GIF file" {
		t.Fatalf("err = %v", err)
	}
	if len(requests()) != 0 {
		t.Fatalf("sent %d requests", len(requests()))
	}
}

func TestUploadFailure(t *testing.T) {
	client, requests := startUploadServer(t, 403)

	_, err := client.Images.Upload(context.Background(), UploadImageParams{File: testPNG})

	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Status != 403 || apiErr.Message != "the image upload failed with status 403" {
		t.Fatalf("err = %v", err)
	}
	if len(requests()) != 2 {
		t.Fatalf("sent %d requests, want 2", len(requests()))
	}
}

func TestDecodesSegments(t *testing.T) {
	segment := decode[Segment](t, `{"id":"seg_1","name":"Pro","alias":null,"description":null,"type":"smart",
		"conditions":{"match":"none","rules":[{"field":"plan","operator":"fuzzy"},{"field":"opened","operator":"at_least","value":{"count":2,"days":30}}]},
		"contact_count":null,"counted_at":null,"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}`)
	if segment.Type != "smart" || segment.Conditions.Match != "none" || segment.Conditions.Rules[0].Operator != "fuzzy" ||
		segment.Conditions.Rules[0].Value != nil || segment.ContactCount != nil || segment.Alias != nil || segment.Description != nil {
		t.Fatalf("segment = %+v", segment)
	}

	page := decode[SegmentPage](t, `{"data":[{"id":"seg_1","name":"Pro","alias":"pro","description":"Paid","type":"static","contact_count":4,
		"counted_at":"2026-10-10T09:00:00.000Z","created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}],
		"total":1,"next_cursor":null,"prev_cursor":null}`)
	if page.Total != 1 || *page.Data[0].Alias != "pro" || *page.Data[0].ContactCount != 4 || page.Data[0].CountedAt == nil {
		t.Fatalf("page = %+v", page)
	}

	members := decode[SegmentMemberPage](t, `{"data":[{"id":"con_1","email":"jane@acme.dev","first_name":null,"last_name":null,"status":"bounced",
		"joined_at":"2026-10-10T09:00:00.000Z"}],"next_cursor":null,"prev_cursor":null}`)
	if members.Data[0].Status != "bounced" || members.Data[0].FirstName != nil {
		t.Fatalf("members = %+v", members)
	}

	if decode[AddedMembers](t, `{"added":2}`).Added != 2 || decode[RemovedMembers](t, `{"removed":3}`).Removed != 3 {
		t.Fatal("member counts did not decode")
	}
}

func TestDecodesTopics(t *testing.T) {
	page := decode[TopicPage](t, `{"data":[{"id":"top_1","name":"News","alias":"product-updates","description":null,"default_subscribed":true,"visibility":"hidden",
		"double_opt_in":false,"form_enabled":false,"sender_name":null,"sender_email":null,"redirect_url":null,"is_default":true,"brand_id":"brd_1",
		"counts":{"subscribed":3,"pending":1,"unsubscribed":0},"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}],
		"next_cursor":null,"prev_cursor":null}`)
	topic := page.Data[0]
	if *topic.Alias != "product-updates" || topic.Visibility != "hidden" || topic.Description != nil || topic.Counts.Pending != 1 || !topic.IsDefault || *topic.BrandID != "brd_1" {
		t.Fatalf("topic = %+v", topic)
	}
}

func TestDecodesBrands(t *testing.T) {
	page := decode[BrandPage](t, `{"data":[{"id":"brd_1","name":"Acme","slug":"acme","logo_url":null,"is_default":true,
		"default_topic_id":"top_1","topic_count":2,"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}],
		"next_cursor":"cur_2","prev_cursor":null}`)
	brand := page.Data[0]
	if brand.Slug != "acme" || brand.LogoURL != nil || !brand.IsDefault || *brand.DefaultTopicID != "top_1" || brand.TopicCount != 2 ||
		brand.CreatedAt.IsZero() || *page.NextCursor != "cur_2" || page.PrevCursor != nil {
		t.Fatalf("brands = %+v", page)
	}
}

func TestDecodesWebhookEndpoints(t *testing.T) {
	base := `"id":"ep_1","name":"Bounces","url":"https://acme.dev","events":["email.bounced","domain.verified"],"status":"paused","disabled_reason":null,
		"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"`

	created := decode[CreatedWebhookEndpoint](t, `{`+base+`,"secret":"whsec_abc"}`)
	if created.Secret != "whsec_abc" || created.ID != "ep_1" || created.Status != "paused" || created.Events[1] != "domain.verified" {
		t.Fatalf("created = %+v", created)
	}

	detail := decode[WebhookEndpointDetail](t, `{`+base+`,"deliveries_24h":1,"success_rate":null,"avg_duration_ms":null,"retrying":0,
		"recent_deliveries":[{"delivery_id":"del_1","event_id":"evt_1","event_type":"email.bounced","endpoint_id":"ep_1","email_id":"em_1","status":200,
		"attempt":1,"duration_ms":40,"created_at":"2026-10-10T09:00:00.000Z","last_attempt_at":"2026-10-10T09:00:00Z","next_attempt_at":null}]}`)
	if detail.SuccessRate != nil || detail.AvgDurationMs != nil || detail.RecentDeliveries[0].Status != 200 || detail.RecentDeliveries[0].NextAttemptAt != nil || detail.URL != "https://acme.dev" {
		t.Fatalf("detail = %+v", detail)
	}

	page := decode[WebhookEndpointPage](t, `{"data":[{`+base+`,"success_rate":99.5,"last_delivery_at":null}],"next_cursor":null,"prev_cursor":null}`)
	if *page.Data[0].SuccessRate != 99.5 || page.Data[0].LastDeliveryAt != nil || page.Data[0].Name != "Bounces" {
		t.Fatalf("page = %+v", page)
	}
}

func TestDecodesContacts(t *testing.T) {
	contact := decode[Contact](t, `{"id":"con_1","email":"jane@acme.dev","first_name":null,"last_name":null,"status":"blocked","language":"en",
		"properties":{"plan":null,"seats":3},"segments":[],"topics":[{"id":"top_1","name":"News","status":"snoozed","subscribed":false},{"id":"top_2","name":"Tips","status":null,"subscribed":true}],
		"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}`)
	if contact.Status != "blocked" || *contact.Topics[0].Status != "snoozed" || contact.Topics[1].Status != nil || contact.FirstName != nil {
		t.Fatalf("contact = %+v", contact)
	}

	page := decode[ContactPage](t, `{"data":[{"id":"con_1","email":"jane@acme.dev","first_name":null,"last_name":null,"properties":{},"status":"subscribed",
		"is_suppressed":true,"segments":[],"last_activity":null,"created_at":"2026-10-10T09:00:00.000Z"}],"total":1,"next_cursor":null,"prev_cursor":null}`)
	if page.Total != 1 || !page.Data[0].IsSuppressed || page.Data[0].LastActivity != nil {
		t.Fatalf("page = %+v", page)
	}

	if decode[StatusOK](t, `{"status":"ok"}`).Status != "ok" {
		t.Fatal("status did not decode")
	}
	if decode[EraseContactResponse](t, `{"status":"done"}`).Status != "done" {
		t.Fatal("erase status did not decode")
	}
}

func TestDecodesEmails(t *testing.T) {
	email := decode[Email](t, `{"id":"em_1","from":"hi@acme.dev","to":["jane@acme.dev"],"cc":[],"bcc":[],"subject":"Hi","tags":[{"name":"kind","value":"receipt"}],
		"status":"quarantined","source":"zapier","scheduled_at":null,"sent_at":null,"created_at":"2026-10-10T09:00:00.000Z"}`)
	if email.Status != "quarantined" || email.Source != "zapier" || email.SentAt != nil || email.Tags[0].Value != "receipt" {
		t.Fatalf("email = %+v", email)
	}

	attachment := decode[Attachment](t, `{"id":"att_1","filename":"a.pdf","content_type":"application/pdf","size":10,"content_id":null,"content_disposition":"attachment",
		"deleted_at":null,"download_url":null,"expires_at":null}`)
	if attachment.ContentID != nil || attachment.DownloadURL != nil || attachment.Size != 10 {
		t.Fatalf("attachment = %+v", attachment)
	}

	rescheduled := decode[RescheduledEmail](t, `{"id":"em_1","scheduled_at":null}`)
	if rescheduled.ScheduledAt != nil {
		t.Fatalf("rescheduled = %+v", rescheduled)
	}

	batch := decode[BatchResponse](t, `{"data":[{"id":"em_1"}]}`)
	if batch.Data[0].ID != "em_1" {
		t.Fatalf("batch = %+v", batch)
	}
}

func TestDecodesEvents(t *testing.T) {
	if decode[SendEventResponse](t, `{"contact_id":"con_1"}`).ContactID != "con_1" {
		t.Fatal("contact id did not decode")
	}
}

func TestInboxRoutes(t *testing.T) {
	paused := true

	checkRoutes(t, []route{
		{method: "GET", path: "/v1/inboxes", query: "after=cur_1&per_page=5&search=support", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.List(ctx, ListInboxesParams{Search: "support", After: "cur_1", PerPage: 5}))
		}},
		{method: "POST", path: "/v1/inboxes", body: `{"name":"Support","local_part":"support","domain_id":"dom_1","destination":"webhook","webhook_endpoint_id":"whk_1"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.Create(ctx, CreateInboxParams{Name: "Support", LocalPart: "support", DomainID: "dom_1", Destination: DestinationWebhook, WebhookEndpointID: "whk_1"}))
		}},
		{method: "GET", path: "/v1/inboxes/inb_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.Get(ctx, "inb_1"))
		}},
		{method: "PATCH", path: "/v1/inboxes/inb_1", body: `{"domain_id":null,"destination":"forward","forward_to":"team@acme.dev","paused":true}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.Update(ctx, "inb_1", UpdateInboxParams{DomainID: Null[string](), Destination: DestinationForward, ForwardTo: Value("team@acme.dev"), Paused: &paused}))
		}},
		{method: "DELETE", path: "/v1/inboxes/inb_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.Delete(ctx, "inb_1"))
		}},
		{method: "POST", path: "/v1/inboxes/inb_1/test", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.SendTest(ctx, "inb_1"))
		}},
		{method: "POST", path: "/v1/inboxes/inb_1/forwarding/resend", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.ResendForwardingLink(ctx, "inb_1"))
		}},
		{method: "GET", path: "/v1/inbound/stats", query: "compare=true&from=2026-10-01&inbox_id=inb_1&to=2026-10-31&tz=Europe%2FBerlin", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Inboxes.Stats(ctx, InboundStatsParams{From: "2026-10-01", To: "2026-10-31", TimeZone: "Europe/Berlin", InboxID: "inb_1", Compare: true}))
		}},
	})
}

func TestMessageRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/messages", query: "inbox_id=inb_1&per_page=5&search=refund&status=held%2Cfailed&tag=billing", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.List(ctx, ListMessagesParams{Status: []MessageStatus{MessageHeld, MessageFailed}, InboxID: "inb_1", Search: "refund", Tag: "billing", PerPage: 5}))
		}},
		{method: "GET", path: "/v1/messages/msg_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.Get(ctx, "msg_1"))
		}},
		{method: "PATCH", path: "/v1/messages/msg_1", body: `{"add_tags":["billing"],"remove_tags":["urgent"]}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.Update(ctx, "msg_1", UpdateMessageParams{AddTags: []string{"billing"}, RemoveTags: []string{"urgent"}}))
		}},
		{method: "POST", path: "/v1/messages/msg_1/release", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.Release(ctx, "msg_1"))
		}},
		{method: "POST", path: "/v1/messages/msg_1/reply", body: `{"from":"Acme <support@acme.dev>","text":"Thanks","reply_all":true}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.Reply(ctx, "msg_1", ReplyMessageParams{From: "Acme <support@acme.dev>", Text: "Thanks", ReplyAll: true}))
		}},
		{method: "GET", path: "/v1/messages/msg_1/timeline", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.Timeline(ctx, "msg_1"))
		}},
		{method: "GET", path: "/v1/messages/tags", query: "search=bil", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.Tags(ctx, MessageTagsParams{Search: "bil"}))
		}},
		{method: "GET", path: "/v1/messages/msg_1/notes", query: "per_page=10", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.ListNotes(ctx, "msg_1", PageParams{PerPage: 10}))
		}},
		{method: "POST", path: "/v1/messages/msg_1/notes", body: `{"body":"Refund approved."}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.CreateNote(ctx, "msg_1", MessageNoteParams{Body: "Refund approved."}))
		}},
		{method: "PATCH", path: "/v1/messages/msg_1/notes/mnt_1", body: `{"body":"Done."}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.UpdateNote(ctx, "msg_1", "mnt_1", MessageNoteParams{Body: "Done."}))
		}},
		{method: "DELETE", path: "/v1/messages/msg_1/notes/mnt_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Messages.DeleteNote(ctx, "msg_1", "mnt_1"))
		}},
	})
}

func TestThreadRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/threads", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Threads.List(ctx, ListThreadsParams{}))
		}},
		{method: "GET", path: "/v1/threads", query: "before=cur_1&inbox_id=inb_1&per_page=5", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Threads.List(ctx, ListThreadsParams{InboxID: "inb_1", Before: "cur_1", PerPage: 5}))
		}},
		{method: "GET", path: "/v1/threads/thr_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Threads.Get(ctx, "thr_1"))
		}},
	})
}

func TestAutomationRoutes(t *testing.T) {
	checkRoutes(t, []route{
		{method: "GET", path: "/v1/automations", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Automations.List(ctx, ListAutomationsParams{}))
		}},
		{method: "GET", path: "/v1/automations", query: "after=cur_1&direction=asc&per_page=5&query=welcome&sort=name&status=draft%2Con", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Automations.List(ctx, ListAutomationsParams{Query: "welcome", Status: []AutomationStatus{AutomationDraft, AutomationOn}, Sort: "name", Direction: "asc", After: "cur_1", PerPage: 5}))
		}},
		{method: "GET", path: "/v1/automations/aut_1", call: func(ctx context.Context, c *Client) error {
			return ignore(c.Automations.Get(ctx, "aut_1"))
		}},
		{method: "POST", path: "/v1/automations/aut_1/status", body: `{"status":"on"}`, call: func(ctx context.Context, c *Client) error {
			return ignore(c.Automations.UpdateStatus(ctx, "aut_1", UpdateAutomationStatusParams{Status: AutomationOn}))
		}},
	})
}

func TestMessageDownloadsReturnTheLink(t *testing.T) {
	var followed bool
	files := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		followed = true
	}))
	t.Cleanup(files.Close)

	client, requests := startServer(t, func(_ int, w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/att_2") {
			reply(w, 403, `{"name":"forbidden","status":403,"message":"The file is blocked"}`)
			return
		}
		w.Header().Set("Location", files.URL+r.URL.Path+"?sig=1")
		w.WriteHeader(http.StatusFound)
	})

	raw, err := client.Messages.GetRaw(context.Background(), "msg_1")
	if err != nil || raw.URL != files.URL+"/v1/messages/msg_1/raw?sig=1" {
		t.Fatalf("raw = %+v, %v", raw, err)
	}

	attachment, err := client.Messages.GetAttachment(context.Background(), "msg_1", "att_1")
	if err != nil || attachment.URL != files.URL+"/v1/messages/msg_1/attachments/att_1?sig=1" {
		t.Fatalf("attachment = %+v, %v", attachment, err)
	}

	_, err = client.Messages.GetAttachment(context.Background(), "msg_1", "att_2")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Name != ErrForbidden {
		t.Fatalf("err = %v", err)
	}

	if followed || len(requests()) != 3 {
		t.Fatalf("followed = %v, requests = %d", followed, len(requests()))
	}
}

func TestDecodesInboxes(t *testing.T) {
	page := decode[InboxPage](t, `{"data":[{"id":"inb_1","name":"Support","local_part":"support","domain_id":null,
		"address":"support@acme.inboxjot.app","host":"acme.inboxjot.app","destination":"webhook",
		"webhook_endpoint":{"id":"whk_1","name":null,"url":null},"forward_to":null,"forward_status":null,"forward_approver":null,"status":"paused",
		"paused_at":"2026-11-20T09:20:00.000Z","paused_by":{"id":"usr_1","name":"Riti Shah"},
		"stats":{"received":12,"failed":1,"held":0,"last_message_at":null,"received_last_day":3,"delivered_last_day":2,"spam_last_day":0,"avg_delivery_ms":null},
		"created_at":"2026-11-20T09:00:00.000Z","updated_at":"2026-11-20T09:20:00.000Z"}],
		"next_cursor":null,"prev_cursor":null,"total":1}`)
	inbox := page.Data[0]
	if page.Total != 1 || inbox.DomainID != nil || inbox.Destination != DestinationWebhook || inbox.WebhookEndpoint.Name != nil ||
		inbox.Status != InboxPaused || inbox.PausedAt == nil || inbox.PausedBy.Name != "Riti Shah" || inbox.Stats.Received != 12 ||
		inbox.Stats.AvgDeliveryMs != nil || inbox.ForwardStatus != nil {
		t.Fatalf("inbox = %+v", inbox)
	}

	stats := decode[InboundStats](t, `{"from":"2026-10-02","to":"2026-10-02","tz":"UTC","refreshed_at":"2026-10-02T09:00:00.000Z",
		"stats":[{"day":"2026-10-02","received":4,"delivered":3,"webhook":2,"api":1,"forwarded":0,"spam":1,"virus":0,"auth_failed":0,"failed":0,"rejected":0,"active_inboxes":2}],
		"total":{"received":4,"delivered":3,"webhook":2,"api":1,"forwarded":0,"spam":1,"virus":0,"auth_failed":0,"failed":0,"rejected":0,"active_inboxes":2},
		"previous":{"from":"2026-10-01","to":"2026-10-01","stats":[{"day":"2026-10-01","received":1}],"total":{"received":1}}}`)
	if stats.TimeZone != "UTC" || stats.Stats[0].Day != "2026-10-02" || stats.Stats[0].Webhook != 2 || stats.Total.ActiveInboxes != 2 ||
		stats.Previous == nil || stats.Previous.From != "2026-10-01" || stats.Previous.Stats[0].Received != 1 || stats.Previous.Total.Received != 1 {
		t.Fatalf("stats = %+v", stats)
	}
}

func TestDecodesMessages(t *testing.T) {
	detail := decode[MessageDetail](t, `{"id":"msg_1","inbox_id":"inb_1","inbox_name":"Support","recipient":"support@acme.dev",
		"from":{"email":"jane@example.com","name":null},"subject":"Refund","preview":"Hi","status":"held","status_reason":"spam",
		"tags":["billing"],"thread_id":"thr_1","attachment_count":1,"size":2048,"received_at":"2026-11-20T09:00:00.000Z",
		"to":["support@acme.dev"],"cc":[],"reply_to":[],"message_id":"<a@example.com>","in_reply_to":null,"references":[],
		"text":"Hi","html":null,"reply_text":"Hi","headers":[{"name":"Subject","value":"Refund"}],
		"authentication":{"spf":"pass","dkim":"pass","dmarc":null},"spam":"fail","virus":"pass",
		"attachments":[{"id":"att_1","filename":"box.jpg","content_type":"image/jpeg","size":1024,"content_id":null,"disposition":"attachment","blocked":false}],
		"deliveries":[{"endpoint_id":"whk_1","endpoint_name":null,"url":null,"status":"failed","response_status":500,"duration_ms":120,"attempts":3,
			"next_attempt_at":null,"last_attempt_at":"2026-11-20T09:05:00.000Z"}],
		"forward":null,"previous_id":null,"next_id":"msg_0"}`)
	if detail.Status != MessageHeld || *detail.StatusReason != "spam" || detail.From.Name != nil || detail.Tags[0] != "billing" ||
		detail.AttachmentCount != 1 || detail.Headers[0].Value != "Refund" || *detail.Authentication.SPF != "pass" ||
		detail.Authentication.DMARC != nil || detail.Attachments[0].Blocked || *detail.Deliveries[0].ResponseStatus != 500 ||
		detail.Forward != nil || *detail.NextID != "msg_0" || detail.ReceivedAt.IsZero() {
		t.Fatalf("detail = %+v", detail)
	}

	timeline := decode[MessageTimeline](t, `{"data":[{"kind":"reply_sent","at":"2026-11-20T09:10:00.000Z","message_id":null,"email_id":"eml_1",
		"name":"Riti Shah","address":"support@acme.dev","recipient":"jane@example.com","text":"Sorted","attachments":[],"status":"delivered","source":"api"}]}`)
	if timeline.Data[0].Kind != "reply_sent" || *timeline.Data[0].EmailID != "eml_1" || timeline.Data[0].MessageID != nil {
		t.Fatalf("timeline = %+v", timeline)
	}

	notes := decode[MessageNotePage](t, `{"data":[{"id":"mnt_1","body":"Refund approved.","author":null,"api_key":{"id":"key_1","name":"Helpdesk"},
		"created_at":"2026-11-20T09:20:00.000Z","updated_at":"2026-11-20T09:20:00.000Z"}],"prev_cursor":null,"next_cursor":null,"total":1}`)
	if notes.Total != 1 || notes.Data[0].Author != nil || notes.Data[0].APIKey.Name != "Helpdesk" {
		t.Fatalf("notes = %+v", notes)
	}
}

func TestDecodesThreads(t *testing.T) {
	page := decode[ThreadPage](t, `{"data":[{"id":"thr_1","inbox_id":null,"subject":"Can I change my plan?","message_count":3,
		"last_message_at":"2026-11-20T12:04:12.000Z","created_at":"2026-11-20T11:40:02.000Z"}],"prev_cursor":null,"next_cursor":"cur_2","total":7}`)
	if page.Total != 7 || *page.NextCursor != "cur_2" || page.Data[0].InboxID != nil || page.Data[0].MessageCount != 3 || page.Data[0].LastMessageAt.IsZero() {
		t.Fatalf("page = %+v", page)
	}

	detail := decode[ThreadDetail](t, `{"id":"thr_1","inbox_id":"inb_1","subject":"Can I change my plan?","message_count":2,
		"last_message_at":"2026-11-20T11:51:30.000Z","created_at":"2026-11-20T11:40:02.000Z",
		"messages":[{"kind":"received","id":"msg_1","from":{"email":"riti@example.com","name":null},"to":["support@acme.dev"],
			"subject":"Can I change my plan?","text":null,"status":"delivered","at":"2026-11-20T11:40:02.000Z"},
			{"kind":"sent","id":"eml_1","from":{"email":"support@acme.dev","name":"Support"},"to":["riti@example.com"],
			"subject":"Re: Can I change my plan?","text":"Sure.","status":"delivered","at":"2026-11-20T11:51:30.000Z"}]}`)
	if detail.ID != "thr_1" || *detail.InboxID != "inb_1" || detail.Messages[0].Kind != ThreadMessageReceived || detail.Messages[0].From.Name != nil ||
		detail.Messages[0].Text != nil || detail.Messages[1].Kind != ThreadMessageSent || *detail.Messages[1].Text != "Sure." ||
		detail.Messages[1].To[0] != "riti@example.com" || detail.Messages[1].At.IsZero() {
		t.Fatalf("detail = %+v", detail)
	}
}

func TestDecodesAutomations(t *testing.T) {
	page := decode[AutomationPage](t, `{"data":[{"id":"aut_1","name":"Welcome series","description":null,"status":"on",
		"trigger":{"type":"event","event":"user.created"},"entered_count":120,"active_count":14,"sent_count":118,
		"turned_on_at":"2026-10-01T12:00:00.000Z","created_at":"2026-09-28T09:00:00.000Z","updated_at":"2026-10-01T12:00:00.000Z",
		"trigger_label":"user.created"},{"id":"aut_2","status":"archived","trigger":null,"turned_on_at":null,"trigger_label":null}],
		"next_cursor":"cur_2","prev_cursor":null}`)
	if page.Data[0].Status != AutomationOn || page.Data[0].Trigger.Type != TriggerEvent || page.Data[0].Trigger.Event != "user.created" ||
		page.Data[0].Description != nil || page.Data[0].EnteredCount != 120 || *page.Data[0].TriggerLabel != "user.created" ||
		page.Data[1].Status != "archived" || page.Data[1].Trigger != nil || page.Data[1].TurnedOnAt != nil || *page.NextCursor != "cur_2" {
		t.Fatalf("page = %+v", page)
	}

	detail := decode[AutomationDetail](t, `{"id":"aut_1","workspace_id":"ws_1","name":"Welcome series","description":null,"status":"off",
		"trigger":{"type":"date_property","property":"renews_at","offset_days":-3,"time":"09:00","time_zone":"America/New_York","yearly":true},
		"steps":{
			"s1":{"id":"s1","type":"send_email","template_id":"tpl_1","from":"","subject":"","next":"s2"},
			"s2":{"id":"s2","type":"wait","amount":2,"unit":"days","window":{"days":["mon","tue"],"start":"09:00","end":"17:00","time_zone":"UTC"},"next":"s3"},
			"s3":{"id":"s3","type":"wait_for_event","paths":[{"event":"order.completed","conditions":null,"next":"s4"}],"timeout_amount":1,"timeout_unit":"hours","on_timeout":"branch","timeout_next":null},
			"s4":{"id":"s4","type":"check_if","paths":[{"name":"Paid","conditions":{"match":"all","rules":[
				{"field":"event.order.completed","operator":"at_least","value":{"count":2,"days":30},"filter":{"match":"any","rules":[{"field":"data.total","operator":"greater_than","value":10}]}},
				{"match":"any","rules":[{"field":"email","operator":"ends_with","value":"@acme.dev"}]}]},"next":"s5"}],"no":null},
			"s5":{"id":"s5","type":"random_split","paths":[{"percent":60,"next":"s6"},{"percent":40,"next":null}]},
			"s6":{"id":"s6","type":"update_topic","action":"subscribe","topic_id":"top_1","next":"s7"},
			"s7":{"id":"s7","type":"track_event","event":"trial.started","data":{"plan":"{{event.plan}}"},"next":null},
			"s8":{"id":"s8","type":"future_step","next":null}},
		"first_step_id":"s1","exit":{"events":[{"event":"account.closed","conditions":null}],"conditions":null},"allow_reentry":true,
		"entered_count":120,"active_count":14,"completed_count":100,"exited_count":6,"sent_count":118,"creator_id":"usr_1",
		"turned_on_at":null,"created_at":"2026-09-28T09:00:00.000Z","updated_at":"2026-10-14T08:30:00.000Z","trigger_label":null,
		"templates":[{"id":"tpl_1","name":"Welcome","subject":"Welcome to Acme","from":"Acme <hello@acme.com>","preheader":"Start here."}],
		"segments":[{"id":"seg_1","name":"Trials","type":"static"}],
		"step_stats":{"s1":{"waiting":0,"sent":118,"opened":74,"clicked":21,"unsubscribed":1,"yes":0,"no":0,"paths":[]},
			"s5":{"waiting":0,"sent":0,"opened":0,"clicked":0,"unsubscribed":0,"yes":0,"no":0,"paths":[70,48]}},
		"problems":[{"step_id":null,"message":"Add a trigger."},{"step_id":"s1","message":"Pick a template."}]}`)

	trigger, steps := detail.Trigger, detail.Steps
	if detail.ID != "aut_1" || detail.WorkspaceID != "ws_1" || detail.Status != AutomationOff || trigger.Type != TriggerDateProperty ||
		trigger.Property != "renews_at" || trigger.OffsetDays != -3 || trigger.TimeZone != "America/New_York" || !trigger.Yearly ||
		*detail.FirstStepID != "s1" || !detail.AllowReentry || detail.CompletedCount != 100 || detail.ExitedCount != 6 ||
		detail.TurnedOnAt != nil || detail.TriggerLabel != nil || detail.Exit.Events[0].Event != "account.closed" || detail.Exit.Conditions != nil {
		t.Fatalf("detail = %+v", detail)
	}
	if steps["s1"].Type != StepSendEmail || *steps["s1"].TemplateID != "tpl_1" || *steps["s1"].Next != "s2" ||
		steps["s2"].Amount != 2 || steps["s2"].Unit != WaitDays || steps["s2"].Window.Days[1] != "tue" || steps["s2"].Window.End != "17:00" ||
		steps["s3"].Paths[0].Event != "order.completed" || steps["s3"].TimeoutUnit != WaitHours || steps["s3"].OnTimeout != TimeoutBranch ||
		steps["s3"].TimeoutNext != nil || steps["s5"].Paths[0].Percent != 60 || steps["s5"].Paths[1].Next != nil ||
		steps["s6"].Action != "subscribe" || *steps["s6"].TopicID != "top_1" || steps["s7"].Event != "trial.started" ||
		steps["s7"].Data["plan"] != "{{event.plan}}" || steps["s8"].Type != "future_step" {
		t.Fatalf("steps = %+v", steps)
	}

	check := steps["s4"].Paths[0]
	rule, group := check.Conditions.Rules[0], check.Conditions.Rules[1]
	if *check.Name != "Paid" || steps["s4"].No != nil || check.Conditions.Match != SegmentMatchAll || rule.Field != "event.order.completed" ||
		rule.Operator != OperatorAtLeast || rule.Value.(map[string]any)["count"] != 2.0 || rule.Filter.Rules[0].Field != "data.total" ||
		group.Match != SegmentMatchAny || group.Rules[0].Operator != OperatorEndsWith || group.Rules[0].Value != "@acme.dev" {
		t.Fatalf("conditions = %+v", check.Conditions)
	}

	if detail.Templates[0].Preheader != "Start here." || detail.Segments[0].Type != SegmentStatic || detail.StepStats["s1"].Opened != 74 ||
		detail.StepStats["s5"].Paths[1] != 48 || detail.Problems[0].StepID != nil || *detail.Problems[1].StepID != "s1" {
		t.Fatalf("detail = %+v", detail)
	}
}

func TestDecodesContactEvents(t *testing.T) {
	page := decode[ContactEventPage](t, `{"data":[{"id":"8f2c1a9b4d7e6f30","event":"order.completed","properties":{"order_id":"4821","total":49},
		"source":"api","occurred_at":"2026-11-14T09:30:00.000Z"}],"prev_cursor":null,"next_cursor":"cur_2"}`)
	if page.Data[0].Event != "order.completed" || page.Data[0].Properties["total"] != 49.0 || page.Data[0].Source != "api" ||
		page.Data[0].OccurredAt.IsZero() || page.PrevCursor != nil || *page.NextCursor != "cur_2" {
		t.Fatalf("page = %+v", page)
	}
}
