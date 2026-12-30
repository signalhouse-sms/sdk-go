package signalhouse

import "context"

// InsightsService handles the AI Insights reads under /insights: reports, what
// replies were about, and the AI read of one message. Access via client.Insights.
//
// Rates in every response are percentages, unrounded. responseRate is replies
// per 100 sends, so it goes above 100 when replies outnumber sends. Text with
// emphasis is {text, highlights}, each highlight a {start, end} range counted in
// Unicode code points (end exclusive), so slice []rune(text)[start:end]. The
// routes return 404 until AI Insights is enabled on the API.
type InsightsService struct {
	client *Client
}

// GetInsightReportParams are the parameters for the GetInsightReport method.
type GetInsightReportParams struct {
	// GroupID is the Group ID.
	GroupID string
	// Level is what the report covers: "account", "subgroup", "brand" or "campaign". Required.
	Level string
	// ID is the subgroup, brand or campaign ID. Required below the account level; leave it empty for account.
	ID string
	// WindowDays is the period in days: "1", "7" or "30". Empty: 7. With StartDate and EndDate, the length they
	// must span, give or take an hour: send "1" or "30" for a range of that length.
	WindowDays string
	// StartDate is the start of the period on your own dates (ISO-8601 date or timestamp), not in the future. Send
	// it with EndDate, or neither. A date names a whole UTC day; for your own day, send timestamps with your UTC
	// offset and DateBounds "exact".
	StartDate string
	// EndDate is the end of the period, inclusive (ISO-8601 date or timestamp): no later than the end of today, and
	// in "exact" mode not a midnight (end at 23:59:59.999). In "exact" mode its UTC offset sets the days of the
	// daily trend.
	EndDate string
	// DateBounds is "day" (each date widened to its whole UTC day) or "exact" (each timestamp as sent). Empty:
	// "day". Only with StartDate and EndDate.
	DateBounds string
}

// GetInsightReport gets the AI Insights report for one campaign, brand,
// subgroup or the whole account, over 1, 7 or 30 days: the last ones, or your
// own dates with StartDate and EndDate. status is ready with figures,
// collecting while the scope has too little traffic or history, and disabled
// when AI Insights are off for the group. Without StartDate and EndDate,
// figures come from the hourly report (UTC days); generatedAt says when they
// were computed. With them, figures are read for your own dates and kept for 5
// minutes; if they are not read within 3 seconds, the server is too busy to
// read them, or the read fails, the hourly report comes back instead, with its
// own window and UTC trend days. With no hourly report yet, a collecting report
// comes back on your dates.
// Roles: api, admin, developer, billing, user.
// GET /insights
func (s *InsightsService) GetInsightReport(ctx context.Context, params GetInsightReportParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"level": params.Level}); err != nil {
		return nil, err
	}
	qs := buildQueryString(map[string]string{
		"groupId":    params.GroupID,
		"level":      params.Level,
		"id":         params.ID,
		"windowDays": params.WindowDays,
		"startDate":  params.StartDate,
		"endDate":    params.EndDate,
		"dateBounds": params.DateBounds,
	})
	return s.client.doJSON(ctx, "GET", "/insights"+qs, nil, opts)
}

// GetReplyInsightsParams are the parameters for the GetReplyInsights method.
type GetReplyInsightsParams struct {
	// GroupID is the Group ID.
	GroupID string
	// StartDate is the start of the range (ISO-8601 date or timestamp). Required by the API.
	StartDate string
	// EndDate is the end of the range (ISO-8601 date or timestamp). Required by the API. The range is at most 31 days.
	EndDate string
	// DateBounds is "day" (each date widened to its whole UTC day) or "exact" (each timestamp as sent). Empty: "day".
	DateBounds string
	// SubgroupID filters by subgroup. Single value or comma-separated list.
	SubgroupID string
	// BrandID filters by brand. Single value or comma-separated list.
	BrandID string
	// CampaignID filters by campaign. Single value or comma-separated list.
	CampaignID string
	// PhoneNumber filters by your sending number. Single value or comma-separated list.
	PhoneNumber string
	// Carrier filters replies by carrier, one name per entry. Each is sent as its own query key, because a comma
	// is read as part of the carrier name.
	Carrier []string
	// Channel filters by channel: tenDLC, virtualLongCode, alphanumeric, tollFree, shortCode or p2p. Single value
	// or comma-separated list.
	Channel string
	// Region filters by region, as on GetAnalytics. Single value or comma-separated list.
	Region string
}

// GetReplyInsights gets what the replies in a date range were about, with the
// same filters as GetAnalytics: counts, reply sentiment, themes by intent and up
// to 3 notable items, read live on every request. status is ready from 200
// scored replies, collecting below that, and disabled when AI Insights are off
// for the group.
// Roles: api, admin, developer, billing, user.
// GET /insights/replies
func (s *InsightsService) GetReplyInsights(ctx context.Context, params GetReplyInsightsParams, opts *RequestOptions) (*Response, error) {
	qs := buildQueryStringRepeated(map[string]string{
		"groupId":     params.GroupID,
		"startDate":   params.StartDate,
		"endDate":     params.EndDate,
		"dateBounds":  params.DateBounds,
		"subgroupId":  params.SubgroupID,
		"brandId":     params.BrandID,
		"campaignId":  params.CampaignID,
		"phoneNumber": params.PhoneNumber,
		"channel":     params.Channel,
		"region":      params.Region,
	}, map[string][]string{"carrier": params.Carrier})
	return s.client.doJSON(ctx, "GET", "/insights/replies"+qs, nil, opts)
}

// GetMessageInsightParams are the parameters for the GetMessageInsight method.
type GetMessageInsightParams struct {
	// GroupID is the Group ID.
	GroupID string
	// ID is the message's _id. Required.
	ID string
}

// GetMessageInsight gets the AI read of one message, made live on every request.
// A reply gets its intent and, when matched, the message it answered; a sent
// message gets its template's figures for the last 7 days and the traits that
// work for or against it. status is ready or disabled.
// Roles: api, admin, developer, billing, user.
// GET /insights/message
func (s *InsightsService) GetMessageInsight(ctx context.Context, params GetMessageInsightParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": params.ID}); err != nil {
		return nil, err
	}
	qs := buildQueryString(map[string]string{
		"groupId": params.GroupID,
		"id":      params.ID,
	})
	return s.client.doJSON(ctx, "GET", "/insights/message"+qs, nil, opts)
}

// GetVoiceInsightsParams are the parameters for the GetVoiceInsights method.
type GetVoiceInsightsParams struct {
	// GroupID is the Group ID.
	GroupID string
	// StartDate is the start of the period (ISO-8601 date or timestamp). Required by the API. A timestamp is used
	// as sent; a date names its whole UTC day.
	StartDate string
	// EndDate is the end of the period, inclusive (ISO-8601 date or timestamp). Required by the API.
	EndDate string
	// PreviousStartDate is the start of the period to compare with. Send it with PreviousEndDate, or neither.
	// Empty: the same length of time just before StartDate.
	PreviousStartDate string
	// PreviousEndDate is the end of the period to compare with, inclusive; before StartDate.
	PreviousEndDate string
	// Direction keeps only "INBOUND" or "OUTBOUND" calls. Empty: both.
	Direction string
	// CallSource filters by call source. Comma-separated list, like "AI_VOICE,WEBRTC".
	CallSource string
	// SubgroupID filters by subgroup.
	SubgroupID string
	// Number filters by phone number: it matches part of either side of the call.
	Number string
	// Carrier filters by carrier.
	Carrier string
}

// GetVoiceInsights gets what needs attention on a group's calls in a period,
// against the period before it: alerts, worst first, and a short AI summary of
// them. status is ready, collecting while the period has fewer than minCalls
// calls, and disabled when voice insights are off for the group.
// Roles: api, admin, developer, billing, user.
// GET /insights/voice
func (s *InsightsService) GetVoiceInsights(ctx context.Context, params GetVoiceInsightsParams, opts *RequestOptions) (*Response, error) {
	qs := buildQueryString(map[string]string{
		"groupId":           params.GroupID,
		"startDate":         params.StartDate,
		"endDate":           params.EndDate,
		"previousStartDate": params.PreviousStartDate,
		"previousEndDate":   params.PreviousEndDate,
		"direction":         params.Direction,
		"callSource":        params.CallSource,
		"subgroupId":        params.SubgroupID,
		"number":            params.Number,
		"carrier":           params.Carrier,
	})
	return s.client.doJSON(ctx, "GET", "/insights/voice"+qs, nil, opts)
}
