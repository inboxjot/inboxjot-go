package webhook

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/inboxjot/inboxjot-go"
)

const (
	specSecret    = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"
	specID        = "msg_p5jXN8AQM9LWM0D4loKWxJek"
	specTimestamp = 1614265330
	specPayload   = `{"test": 2432232314}`
	specSignature = "v1,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE="
)

func makeHeaders(id string, timestamp int64, signature string) http.Header {
	headers := http.Header{}
	headers.Set("webhook-id", id)
	headers.Set("webhook-timestamp", strconv.FormatInt(timestamp, 10))
	headers.Set("webhook-signature", signature)

	return headers
}

func TestSignsLikeTheStandardWebhooksSpec(t *testing.T) {
	now := time.Unix(specTimestamp, 0)

	signature, err := Sign(specSecret, specID, now, []byte(specPayload))
	if err != nil || signature != specSignature {
		t.Fatalf("Sign = %q, %v", signature, err)
	}

	headers := makeHeaders(specID, specTimestamp, "v1,bm90IGl0 "+specSignature)
	_, err = verify([]byte(specPayload), headers, specSecret, now)
	if err != nil {
		t.Fatalf("verify = %v", err)
	}
}

func TestSignsWithASecretMadeBeforeTheSwitch(t *testing.T) {
	secret := "whsec_3kTmPqZ8vXw2RbN7cYhJ4dLsF9gA6eUu"

	signature, err := Sign(secret, "evt_1", time.Unix(1, 0), []byte("{}"))
	if err != nil || signature[:3] != "v1," {
		t.Fatalf("Sign = %q, %v", signature, err)
	}
}

func TestVerifiesAndDecodesEvents(t *testing.T) {
	secret := "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"
	now := time.Now()

	cases := []struct {
		payload string
		check   func(*Event) bool
	}{
		{
			`{"id":"evt_1","type":"email.bounced","created_at":"2026-10-10T09:00:00.000Z",` +
				`"data":{"email_id":"em_1","to":["jane@acme.dev"],"from":"hi@acme.dev","subject":"Hi",` +
				`"tags":[{"name":"kind","value":"receipt"}],"bounce":{"type":"permanent","message":"No mailbox"}}}`,
			func(e *Event) bool {
				return e.Type == EmailBounced &&
					e.Email.Bounce.Type == BouncePermanent &&
					e.Email.Complaint == nil &&
					e.Email.Tags[0].Value == "receipt" &&
					e.Contact == nil
			},
		},
		{
			`{"id":"evt_3","type":"email.clicked","created_at":"2026-10-10T09:00:00.000Z",` +
				`"data":{"email_id":"em_1","to":["jane@acme.dev"],"from":"hi@acme.dev","subject":"Hi",` +
				`"actor":"apple_mpp","link":"https://acme.dev"}}`,
			func(e *Event) bool {
				return e.Type == EmailClicked &&
					e.Email.Actor == ActorAppleMPP &&
					e.Email.Link == "https://acme.dev" &&
					e.Email.Bounce == nil
			},
		},
		{
			`{"id":"evt_4","type":"email.complained","created_at":"2026-10-10T09:00:00.000Z",` +
				`"data":{"email_id":"em_1","to":["jane@acme.dev"],"from":"hi@acme.dev","subject":"Hi",` +
				`"complaint":{"type":"abuse"}}}`,
			func(e *Event) bool {
				return e.Type == EmailComplained &&
					e.Email.Complaint.Type == ComplaintAbuse
			},
		},
		{
			`{"id":"evt_7","type":"email.received","created_at":"2026-11-20T09:00:00.000Z",` +
				`"data":{"message_id":"msg_1","inbox_id":"inb_1","thread_id":null,"from":"jane@example.com",` +
				`"to":["support@acme.dev"],"cc":[],"recipient":"support@acme.dev","subject":"Refund",` +
				`"message_header_id":"<a@example.com>","in_reply_to":null,"received_at":"2026-11-20T09:00:00.000Z",` +
				`"status":"delivered","tags":["billing"],"attachments":[{"id":"att_1","filename":"box.jpg",` +
				`"content_type":"image/jpeg","size":1024,"content_id":null,"disposition":"attachment"}],` +
				`"authentication":{"spf":"pass","dkim":"pass","dmarc":"fail"},"spam":null,"virus":"pass"}}`,
			func(e *Event) bool {
				return e.Type == EmailReceived &&
					e.Received.MessageID == "msg_1" &&
					e.Received.Tags[0] == "billing" &&
					e.Received.Attachments[0].Filename == "box.jpg" &&
					*e.Received.Authentication.DMARC == "fail" &&
					e.Received.Spam == nil &&
					e.Email == nil
			},
		},
		{
			`{"id":"evt_8","type":"email.held","created_at":"2026-11-20T09:00:00.000Z",` +
				`"data":{"message_id":"msg_2","inbox_id":"inb_1","thread_id":null,"from":"spam@example.com",` +
				`"to":["support@acme.dev"],"cc":[],"recipient":"support@acme.dev","subject":"Win",` +
				`"message_header_id":null,"in_reply_to":null,"received_at":"2026-11-20T09:00:00.000Z",` +
				`"status":"held","tags":[],"attachments":[],` +
				`"authentication":{"spf":"fail","dkim":null,"dmarc":"fail"},"spam":"fail","virus":"pass"}}`,
			func(e *Event) bool {
				return e.Type == EmailHeld &&
					e.Received.MessageID == "msg_2" &&
					e.Received.Status == "held" &&
					*e.Received.Spam == "fail" &&
					e.Email == nil
			},
		},
		{
			`{"id":"evt_2","type":"contact.updated","created_at":"2026-10-10T09:00:00.000Z",` +
				`"data":{"contact_id":"ct_1","email":"jane@acme.dev","first_name":null,"last_name":"Doe",` +
				`"status":"subscribed","language":"en","properties":{"plan":"pro"},` +
				`"created_at":"2026-10-10T09:00:00.000Z","updated_at":"2026-10-10T09:00:00.000Z"}}`,
			func(e *Event) bool {
				return e.Type == ContactUpdated &&
					e.Contact.FirstName == nil &&
					e.Contact.Properties["plan"] == "pro" &&
					e.Email == nil
			},
		},
		{
			`{"id":"evt_9","type":"contact.unsubscribed","created_at":"2026-10-17T09:30:00.000Z",` +
				`"data":{"contact_id":"con_1","email":"riti@example.com","user_id":null,"brand_id":"brd_1",` +
				`"source":"one_click","email_id":"eml_1","tags":[{"name":"campaign","value":"spring"}]}}`,
			func(e *Event) bool {
				return e.Type == ContactUnsubscribed &&
					e.Subscription.BrandID == "brd_1" &&
					e.Subscription.TopicID == "" &&
					e.Subscription.UserID == nil &&
					e.Subscription.Source == SourceOneClick &&
					e.Subscription.EmailID == "eml_1" &&
					e.Subscription.Tags[0].Value == "spring" &&
					e.Contact == nil
			},
		},
		{
			`{"id":"evt_10","type":"contact.topic.subscribed","created_at":"2026-10-17T09:30:00.000Z",` +
				`"data":{"contact_id":"con_1","email":"riti@example.com","user_id":"usr_42","topic_id":"top_1",` +
				`"source":"form"}}`,
			func(e *Event) bool {
				return e.Type == ContactTopicSubscribed &&
					e.Subscription.TopicID == "top_1" &&
					e.Subscription.BrandID == "" &&
					*e.Subscription.UserID == "usr_42" &&
					e.Subscription.Source == SourceForm &&
					e.Subscription.EmailID == "" &&
					e.Subscription.Tags == nil &&
					e.Contact == nil
			},
		},
		{
			`{"id":"evt_11","type":"campaign.sent","created_at":"2026-10-17T10:05:00.000Z",` +
				`"data":{"campaign_id":"cmp_1","name":"Spring sale","topic_id":"top_1","queued_count":1840,` +
				`"skipped_count":12,"started_at":null,"completed_at":"2026-10-17T10:05:00.000Z"}}`,
			func(e *Event) bool {
				return e.Type == CampaignSent &&
					e.Campaign.CampaignID == "cmp_1" &&
					e.Campaign.QueuedCount == 1840 &&
					e.Campaign.SkippedCount == 12 &&
					e.Campaign.StartedAt == nil &&
					e.Campaign.CompletedAt.Equal(time.Date(2026, 10, 17, 10, 5, 0, 0, time.UTC))
			},
		},
		{
			`{"id":"evt_12","type":"suppression.created","created_at":"2026-10-17T09:30:00.000Z",` +
				`"data":{"suppression_id":"sup_1","email":"riti@example.com","reason":"bounce","scope":"all",` +
				`"expires_at":null,"email_id":"eml_1","tags":[{"name":"flow","value":"welcome"}]}}`,
			func(e *Event) bool {
				return e.Type == SuppressionCreated &&
					e.Suppression.SuppressionID == "sup_1" &&
					e.Suppression.Reason == ReasonBounce &&
					e.Suppression.Scope == ScopeAll &&
					e.Suppression.ExpiresAt == nil &&
					e.Suppression.EmailID == "eml_1" &&
					e.Suppression.Tags[0].Value == "welcome"
			},
		},
		{
			`{"id":"evt_14","type":"domain.verified","created_at":"2026-10-17T09:30:00.000Z",` +
				`"data":{"domain_id":"dom_1","name":"send.acme.dev","status":"verified","region":"us-east-1",` +
				`"records":[{"kind":"dkim","type":"TXT","name":"inboxjot._domainkey.send.acme.dev",` +
				`"value":"v=DKIM1; k=rsa; p=MIGf","status":"verified"}]}}`,
			func(e *Event) bool {
				return e.Type == DomainVerified &&
					e.Domain.DomainID == "dom_1" &&
					e.Domain.Status == inboxjot.DomainVerified &&
					e.Domain.Region == "us-east-1" &&
					e.Domain.Records[0].Kind == inboxjot.RecordDKIM &&
					e.Domain.Records[0].Priority == nil &&
					e.Domain.Records[0].Status == inboxjot.DomainVerified
			},
		},
	}

	for _, tc := range cases {
		payload := []byte(tc.payload)
		signature, _ := Sign(secret, "evt_1", now, payload)
		headers := makeHeaders("evt_1", now.Unix(), signature)

		event, err := Verify(payload, headers, secret)
		if err != nil || !tc.check(event) {
			t.Fatalf("Verify = %+v, %v", event, err)
		}
	}
}

func TestRejectsBadRequests(t *testing.T) {
	now := time.Unix(specTimestamp, 0)
	otherVersion := "v1a,g0hM9SsE+OTPJTGt/tmIKtSyZlE3uFJELVlNIOLJ1OE="

	cases := []struct {
		name    string
		headers http.Header
		payload string
		want    error
	}{
		{
			name:    "missing headers",
			headers: http.Header{},
			payload: specPayload,
			want:    ErrMissingHeaders,
		},
		{
			name:    "changed payload",
			headers: makeHeaders(specID, specTimestamp, specSignature),
			payload: `{"test": 1}`,
			want:    ErrInvalidSignature,
		},
		{
			name:    "changed id",
			headers: makeHeaders("msg_other", specTimestamp, specSignature),
			payload: specPayload,
			want:    ErrInvalidSignature,
		},
		{
			name:    "other version",
			headers: makeHeaders(specID, specTimestamp, otherVersion),
			payload: specPayload,
			want:    ErrInvalidSignature,
		},
		{
			name:    "old timestamp",
			headers: makeHeaders(specID, specTimestamp-301, specSignature),
			payload: specPayload,
			want:    ErrInvalidTimestamp,
		},
		{
			name:    "future timestamp",
			headers: makeHeaders(specID, specTimestamp+301, specSignature),
			payload: specPayload,
			want:    ErrInvalidTimestamp,
		},
		{
			name:    "largest timestamp",
			headers: makeHeaders(specID, math.MaxInt64, specSignature),
			payload: specPayload,
			want:    ErrInvalidTimestamp,
		},
		{
			name:    "smallest timestamp",
			headers: makeHeaders(specID, math.MinInt64, specSignature),
			payload: specPayload,
			want:    ErrInvalidTimestamp,
		},
	}

	for _, tc := range cases {
		_, err := verify([]byte(tc.payload), tc.headers, specSecret, now)
		if !errors.Is(err, tc.want) {
			t.Fatalf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
}

func TestDecodesUnknownValues(t *testing.T) {
	payload := []byte(`{"id":"evt_5","type":"email.new_thing","created_at":"2026-10-10T09:00:00.000Z",` +
		`"data":{"email_id":"em_1","to":["jane@acme.dev"],"from":"hi@acme.dev","subject":"Hi","actor":"robot",` +
		`"bounce":{"type":"strange","message":"?"}}}`)
	now := time.Now()
	signature, _ := Sign(specSecret, "evt_5", now, payload)

	event, err := Verify(payload, makeHeaders("evt_5", now.Unix(), signature), specSecret)
	if err != nil {
		t.Fatal(err)
	}
	if event.Email.Actor != "robot" || event.Email.Bounce.Type != "strange" {
		t.Fatalf("email = %+v", event.Email)
	}

	payload = []byte(`{"id":"evt_6","type":"campaign.started","created_at":"2026-10-10T09:00:00.000Z","data":{"id":"cmp_1"}}`)
	signature, _ = Sign(specSecret, "evt_6", now, payload)

	event, err = Verify(payload, makeHeaders("evt_6", now.Unix(), signature), specSecret)
	if err != nil {
		t.Fatal(err)
	}
	if event.Email != nil || event.Contact != nil || event.Campaign != nil || string(event.Data) != `{"id":"cmp_1"}` {
		t.Fatalf("event = %+v", event)
	}
}
