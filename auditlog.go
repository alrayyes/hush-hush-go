package hushhush

import (
	"context"
	"net/http"
	"time"

	"github.com/alrayyes/hush-hush-go/v5/internal/genclient"
)

// AuditLogFilter narrows a QueryAuditLog call. Filters combine with AND
// when more than one is set. QueryAuditLog returns one page of the
// matching result set, oldest first unless Sort or Order says otherwise.
// Set Limit to the page size (server default 50, max 500). To fetch the
// next page, set After to the previous page's last Id in the default order,
// or Cursor to it when Sort or Order is set. A short page (fewer than Limit
// entries) means nothing is left.
type AuditLogFilter struct {
	ObjectID *string
	Caller   *string
	// Actor restricts to entries authenticated by this verified actor — a
	// token id, or the admin account's own actor id. Unlike Caller, this
	// is never self-reported.
	Actor *string
	// Action restricts to entries with any of these actions. An empty
	// slice sends nothing.
	Action []AuditAction
	// NotAction drops entries with any of these actions. NotAction: []AuditAction{ActionRead}
	// is "everything except reads", and it also covers actions added later.
	// With both set, an entry must match Action and not match NotAction.
	NotAction []AuditAction
	From      *time.Time
	To        *time.Time
	// After restricts to entries recorded after this entry id.
	After *int64
	// Limit caps how many entries a single call returns.
	Limit *int32
	// Before restricts to entries recorded before this entry id.
	Before *int64
	// Sort orders the whole log by a column instead of by entry id. Page a
	// sorted query with Cursor, not After or Before.
	Sort *AuditSort
	// Order is the sort direction; the server default is ascending.
	Order *AuditOrder
	// Cursor is the last entry id of the page you have: the call returns the
	// entries that follow it in the order Sort and Order give.
	Cursor *int64
}

// QueryAuditLog returns one page of the audit log entries matching
// filter, oldest first unless Sort or Order say otherwise, exactly as hush-hush returns them. It needs a
// write token (WithAPIKey).
func (c *Client) QueryAuditLog(ctx context.Context, filter AuditLogFilter) ([]AuditLogEntry, error) {
	params := &genclient.QueryAuditLogParams{
		ObjectId:  filter.ObjectID,
		Caller:    filter.Caller,
		Actor:     filter.Actor,
		Action:    actions(filter.Action),
		NotAction: actions(filter.NotAction),
		From:      filter.From,
		To:        filter.To,
		After:     filter.After,
		Limit:     filter.Limit,
		Before:    filter.Before,
		Sort:      filter.Sort,
		Order:     filter.Order,
		Cursor:    filter.Cursor,
	}
	resp, err := c.api.QueryAuditLogWithResponse(ctx, params, c.authEditor)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, newAPIError(resp.StatusCode(), resp.HTTPResponse.Header, resp.Body)
	}
	return *resp.JSON200, nil
}

// actions turns a filter slice into the optional pointer the generated
// params want: nil, not an empty list, when there is nothing to send.
func actions(list []AuditAction) *[]AuditAction {
	if len(list) == 0 {
		return nil
	}
	return &list
}

// AuditLogFilterOptions returns every object id, caller and actor the audit
// log holds, so QueryAuditLog can be filtered by a value that exists. It needs a
// write token (WithAPIKey).
func (c *Client) AuditLogFilterOptions(ctx context.Context) (*AuditLogFilterOptions, error) {
	resp, err := c.api.QueryAuditLogFilterOptionsWithResponse(ctx, c.authEditor)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, newAPIError(resp.StatusCode(), resp.HTTPResponse.Header, resp.Body)
	}
	return resp.JSON200, nil
}
