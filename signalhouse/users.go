package signalhouse

import (
	"context"
	"fmt"
	"net/url"
)

// UsersService handles user-related API calls.
type UsersService struct {
	client      *Client
	enableAdmin bool

	// Admin contains admin-only user methods. Only populated when EnableAdmin is true.
	Admin *UsersAdminService
}

// UsersAdminService contains admin-only user methods.
type UsersAdminService struct {
	client *Client
}

// GetUsersParams are the parameters for the GetUsers method.
type GetUsersParams struct {
	ID       string
	GroupID  string
	UserType string
	// GroupIDs (staff-only, without ID or GroupID; the API rejects that with a 400) keeps only users whose active group is one of these group IDs.
	GroupIDs []string
	// SubgroupIDs (staff-only, without ID or GroupID) keeps only users whose active group is the parent group of one of these subgroup IDs.
	SubgroupIDs []string
	// Status (staff-only, without ID or GroupID) keeps only users with one of these statuses (active, inactive).
	Status []string
}

// GetUsers returns a list of users with optional filters.
func (s *UsersService) GetUsers(ctx context.Context, params GetUsersParams, opts *RequestOptions) (*Response, error) {
	qs := buildQueryStringRepeated(map[string]string{
		"id":       params.ID,
		"groupId":  params.GroupID,
		"userType": params.UserType,
	}, map[string][]string{
		"groupIds":    params.GroupIDs,
		"subgroupIds": params.SubgroupIDs,
		"status":      params.Status,
	})
	return s.client.doJSON(ctx, "GET", "/user"+qs, nil, opts)
}

// CreateUserData represents the data for creating a user.
type CreateUserData struct {
	GroupID          string `json:"groupId"`
	Role             string `json:"role"`
	Password         string `json:"password"`
	Email            string `json:"email"`
	FirstName        string `json:"firstName,omitempty"`
	LastName         string `json:"lastName,omitempty"`
	CompanyName      string `json:"companyName,omitempty"`
	Phone            string `json:"phone,omitempty"`
	ProfileImageLink string `json:"profileImageLink,omitempty"`
	AddressLine1     string `json:"addressLine1,omitempty"`
	AddressLine2     string `json:"addressLine2,omitempty"`
	City             string `json:"city,omitempty"`
	State            string `json:"state,omitempty"`
	Country          string `json:"country,omitempty"`
	PostalCode       string `json:"postalCode,omitempty"`
	SignupSource     string `json:"signupSource,omitempty"`
}

// CreateUserParams are the parameters for the CreateUser method.
type CreateUserParams struct {
	Data CreateUserData
}

// CreateUser creates a new user.
func (s *UsersService) CreateUser(ctx context.Context, params CreateUserParams, opts *RequestOptions) (*Response, error) {
	return s.client.doJSON(ctx, "POST", "/user", params.Data, opts)
}

// CreateServiceUserData represents the data for creating a service user.
type CreateServiceUserData struct {
	GroupID string `json:"groupId"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	// AllowedIPs restricts the API key to these IPv4/IPv6 addresses or CIDR ranges (max 100).
	// Empty means no IP restriction. Customer API keys (role "api") only.
	AllowedIPs []string `json:"allowedIps,omitempty"`
	// AllowedCountries restricts the API key to these ISO 3166-1 alpha-2 country codes, e.g. "US"
	// (max 250). Empty means no country restriction. Customer API keys (role "api") only.
	AllowedCountries []string `json:"allowedCountries,omitempty"`
	// AllowedDestinationCountries limits the API key to sending messages to these ISO 3166-1 alpha-2
	// country codes (max 250). A send to any other country is rejected with 403
	// DESTINATION_COUNTRY_NOT_ALLOWED. Empty means any country. Customer API keys (role "api") only.
	AllowedDestinationCountries []string `json:"allowedDestinationCountries,omitempty"`
}

// CreateServiceUserParams are the parameters for the CreateServiceUser method.
type CreateServiceUserParams struct {
	Data CreateServiceUserData
}

// CreateServiceUser creates a new service user (API key).
func (s *UsersService) CreateServiceUser(ctx context.Context, params CreateServiceUserParams, opts *RequestOptions) (*Response, error) {
	return s.client.doJSON(ctx, "POST", "/user/serviceuser", params.Data, opts)
}

// UpdateUserData represents the data for updating a user.
type UpdateUserData struct {
	Role             string `json:"role,omitempty"`
	Email            string `json:"email,omitempty"`
	FirstName        string `json:"firstName,omitempty"`
	LastName         string `json:"lastName,omitempty"`
	CompanyName      string `json:"companyName,omitempty"`
	Phone            string `json:"phone,omitempty"`
	ProfileImageLink string `json:"profileImageLink,omitempty"`
	AddressLine1     string `json:"addressLine1,omitempty"`
	AddressLine2     string `json:"addressLine2,omitempty"`
	City             string `json:"city,omitempty"`
	State            string `json:"state,omitempty"`
	Country          string `json:"country,omitempty"`
	PostalCode       string `json:"postalCode,omitempty"`
	// Status is "active" or "inactive". Setting an API key to "inactive" revokes it permanently: a
	// revoked key cannot be reactivated.
	Status string `json:"status,omitempty"`
	// AllowedIPs replaces a customer API key's allowed addresses/CIDR ranges. nil leaves them
	// unchanged; a pointer to an empty slice (e.g. &[]string{}) removes the restriction. A pointer to
	// a nil slice encodes as null and is rejected. Requires an interactive admin or developer session:
	// an API key cannot change its own restrictions.
	AllowedIPs *[]string `json:"allowedIps,omitempty"`
	// AllowedCountries replaces a customer API key's allowed ISO 3166-1 alpha-2 country codes. nil
	// leaves them unchanged; a pointer to an empty slice removes the restriction.
	AllowedCountries *[]string `json:"allowedCountries,omitempty"`
	// AllowedDestinationCountries replaces the countries a customer API key may send to. nil leaves
	// them unchanged; a pointer to an empty slice allows any country again.
	AllowedDestinationCountries *[]string `json:"allowedDestinationCountries,omitempty"`
}

// UpdateUserParams are the parameters for the UpdateUser method.
type UpdateUserParams struct {
	ID   string
	Data UpdateUserData
}

// UpdateUser updates a user's information. A developer may only revoke a customer API key in the developer's active
// group (Status "inactive") or change its restrictions, from an interactive session (not a connector token); a
// developer cannot reactivate a key, change any other field, or update a human user.
func (s *UsersService) UpdateUser(ctx context.Context, params UpdateUserParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": params.ID}); err != nil {
		return nil, err
	}
	path := fmt.Sprintf("/user/%s", url.PathEscape(params.ID))
	return s.client.doJSON(ctx, "PUT", path, params.Data, opts)
}

// DeleteUserParams are the parameters for the DeleteUser method.
type DeleteUserParams struct {
	ID string
}

// DeleteUser deletes (marks as inactive) a user.
func (s *UsersService) DeleteUser(ctx context.Context, params DeleteUserParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": params.ID}); err != nil {
		return nil, err
	}
	path := fmt.Sprintf("/user/%s", url.PathEscape(params.ID))
	return s.client.doJSON(ctx, "DELETE", path, nil, opts)
}

// GetNotificationPreferencesParams are the parameters for the GetNotificationPreferences method.
type GetNotificationPreferencesParams struct {
	ID string
}

// GetNotificationPreferences returns notification preferences for a user.
func (s *UsersService) GetNotificationPreferences(ctx context.Context, params GetNotificationPreferencesParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": params.ID}); err != nil {
		return nil, err
	}
	path := fmt.Sprintf("/user/%s/notification-preferences", url.PathEscape(params.ID))
	return s.client.doJSON(ctx, "GET", path, nil, opts)
}

// NotificationPreference represents a single notification preference entry.
type NotificationPreference struct {
	Name  string `json:"name"`
	Web   bool   `json:"web"`
	Email bool   `json:"email"`
}

// UpdateNotificationPreferencesParams are the parameters for the UpdateNotificationPreferences method.
type UpdateNotificationPreferencesParams struct {
	ID                      string
	NotificationPreferences []NotificationPreference `json:"notificationPreferences"`
}

// UpdateNotificationPreferences updates notification preferences for a user.
func (s *UsersService) UpdateNotificationPreferences(ctx context.Context, params UpdateNotificationPreferencesParams, opts *RequestOptions) (*Response, error) {
	if err := require(map[string]string{"id": params.ID}); err != nil {
		return nil, err
	}
	if len(params.NotificationPreferences) == 0 {
		return nil, &ValidationError{Field: "notificationPreferences"}
	}
	path := fmt.Sprintf("/user/%s/notification-preferences", url.PathEscape(params.ID))
	body := map[string]interface{}{
		"notificationPreferences": params.NotificationPreferences,
	}
	return s.client.doJSON(ctx, "PUT", path, body, opts)
}

// AdminGetUsersParams are the parameters for the admin GetUsers method.
type AdminGetUsersParams struct {
	Email    string
	UserType string
	// GroupIDs keeps only users whose active group is one of these group IDs.
	// GroupIDs, SubgroupIDs and Status cannot be combined with Email; the API rejects that with a 400.
	GroupIDs []string
	// SubgroupIDs keeps only users whose active group is the parent group of one of these subgroup IDs.
	SubgroupIDs []string
	// Status keeps only users with one of these statuses (active, inactive).
	Status []string
}

// GetUsers returns a list of all users. Admin only.
func (s *UsersAdminService) GetUsers(ctx context.Context, params AdminGetUsersParams, opts *RequestOptions) (*Response, error) {
	qs := buildQueryStringRepeated(map[string]string{
		"email":    params.Email,
		"userType": params.UserType,
	}, map[string][]string{
		"groupIds":    params.GroupIDs,
		"subgroupIds": params.SubgroupIDs,
		"status":      params.Status,
	})
	return s.client.doJSON(ctx, "GET", "/user"+qs, nil, opts)
}

// AdminGetUserFilterOptionsParams are the parameters for the admin GetUserFilterOptions method.
type AdminGetUserFilterOptionsParams struct {
	// Search is 3 to 100 characters matched against group and subgroup IDs and names.
	Search string
	// Limit is the maximum options of each kind (1 to 100, default 25).
	Limit string
}

// GetUserFilterOptions returns the group and subgroup options for the admin users list filters, bounded and
// searchable. Admin only.
func (s *UsersAdminService) GetUserFilterOptions(ctx context.Context, params AdminGetUserFilterOptionsParams, opts *RequestOptions) (*Response, error) {
	qs := buildQueryString(map[string]string{
		"search": params.Search,
		"limit":  params.Limit,
	})
	return s.client.doJSON(ctx, "GET", "/user/filter-options"+qs, nil, opts)
}

// AdminCreateInternalUserParams are the parameters for the admin CreateInternalUser method.
type AdminCreateInternalUserParams struct {
	Data map[string]interface{}
}

// CreateInternalUser creates a new internal user. Admin only.
func (s *UsersAdminService) CreateInternalUser(ctx context.Context, params AdminCreateInternalUserParams, opts *RequestOptions) (*Response, error) {
	if err := requireNonNil(map[string]interface{}{"data": params.Data}); err != nil {
		return nil, err
	}
	return s.client.doJSON(ctx, "POST", "/user/signalhouse", params.Data, opts)
}
