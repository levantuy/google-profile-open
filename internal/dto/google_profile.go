package dto

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type OpenProfileRequest struct {
	URLs []string `json:"urls" binding:"required,min=1,dive,omitempty,url"`
}

type OpenAttempt struct {
	ProfileID string `json:"profileId"`
	URL       string `json:"url"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
}

type OpenSummary struct {
	Enabled       bool          `json:"enabled"`
	RequestedURLs int           `json:"requestedUrls"`
	Profiles      int           `json:"profiles"`
	TotalAttempts int           `json:"totalAttempts"`
	SuccessCount  int           `json:"successCount"`
	FailedCount   int           `json:"failedCount"`
	Attempts      []OpenAttempt `json:"attempts,omitempty"`
}

type GoogleProfileCriteria struct {
	ID                 *int64
	IDGTE              *int64
	IDLTE              *int64
	ComputerID         *int
	ProfileID          *string
	ProfileIDSpecified *bool
	Status             *int
	Email              *string
	From               *time.Time
	To                 *time.Time
}

type SortField struct {
	Field string
	Asc   bool
}

type Pageable struct {
	Page int
	Size int
	Sort []SortField
}

type PageMeta struct {
	Page          int   `json:"page"`
	Size          int   `json:"size"`
	TotalElements int64 `json:"totalElements"`
	TotalPages    int   `json:"totalPages"`
	Sort          []any `json:"sort"`
}

type PagedResponse[T any] struct {
	Data []T      `json:"data"`
	Meta PageMeta `json:"meta"`
}

type OpenProfileResponse[T any] struct {
	Data []T         `json:"data"`
	Meta PageMeta    `json:"meta"`
	Open OpenSummary `json:"open"`
}

type DiagnoseProfile struct {
	ProfileID  string `json:"profileId"`
	ProfileDir string `json:"profileDir,omitempty"`
	Exists     bool   `json:"exists"`
	Error      string `json:"error,omitempty"`
}

type OpenDiagnoseSummary struct {
	OpenEnabled       bool              `json:"openEnabled"`
	ChromePath        string            `json:"chromePath"`
	ChromePathExists  bool              `json:"chromePathExists"`
	UserDataDir       string            `json:"userDataDir,omitempty"`
	UserDataDirExists bool              `json:"userDataDirExists"`
	Profiles          int               `json:"profiles"`
	ExistingProfiles  int               `json:"existingProfiles"`
	MissingProfiles   int               `json:"missingProfiles"`
	Details           []DiagnoseProfile `json:"details,omitempty"`
}

type OpenProfileDiagnoseResponse[T any] struct {
	Data     []T                 `json:"data"`
	Meta     PageMeta            `json:"meta"`
	Diagnose OpenDiagnoseSummary `json:"diagnose"`
}

func ParseCriteria(c *gin.Context) (GoogleProfileCriteria, error) {
	criteria := GoogleProfileCriteria{}

	if value := firstNonEmpty(c.Query("id"), c.Query("id.equals")); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return criteria, fmt.Errorf("invalid id")
		}
		criteria.ID = &parsed
	}

	if value := firstNonEmpty(c.Query("id.greaterThanOrEqual"), c.Query("id.gte")); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return criteria, fmt.Errorf("invalid id.greaterThanOrEqual")
		}
		criteria.IDGTE = &parsed
	}

	if value := firstNonEmpty(c.Query("id.lessThanOrEqual"), c.Query("id.lte")); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return criteria, fmt.Errorf("invalid id.lessThanOrEqual")
		}
		criteria.IDLTE = &parsed
	}

	if value := firstNonEmpty(c.Query("profileId.contains"), c.Query("profileId")); value != "" {
		criteria.ProfileID = &value
	}

	if value := firstNonEmpty(c.Query("profileId.specified")); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return criteria, fmt.Errorf("invalid profileId.specified")
		}
		criteria.ProfileIDSpecified = &parsed
	}

	if value := firstNonEmpty(c.Query("computerId.equals"), c.Query("computerId")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return criteria, fmt.Errorf("invalid computerId")
		}
		criteria.ComputerID = &parsed
	}

	if value := firstNonEmpty(c.Query("status.equals"), c.Query("status")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return criteria, fmt.Errorf("invalid status")
		}
		criteria.Status = &parsed
	}

	if value := firstNonEmpty(c.Query("emailId.equals"), c.Query("email")); value != "" {
		criteria.Email = &value
	}

	if value := firstNonEmpty(c.Query("createAt.greaterThanOrEqual"), c.Query("createAtFrom")); value != "" {
		parsed, err := parseTime(value)
		if err != nil {
			return criteria, fmt.Errorf("invalid createAt.greaterThanOrEqual")
		}
		criteria.From = &parsed
	}

	if value := firstNonEmpty(c.Query("createAt.lessThanOrEqual"), c.Query("createAtTo")); value != "" {
		parsed, err := parseTime(value)
		if err != nil {
			return criteria, fmt.Errorf("invalid createAt.lessThanOrEqual")
		}
		criteria.To = &parsed
	}

	return criteria, nil
}

func ParsePageable(c *gin.Context) (Pageable, error) {
	page := 0
	size := 20

	if p := c.DefaultQuery("page", "0"); p != "" {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 {
			return Pageable{}, fmt.Errorf("invalid page")
		}
		page = v
	}

	if s := c.DefaultQuery("size", "20"); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 || v > 200 {
			return Pageable{}, fmt.Errorf("invalid size")
		}
		size = v
	}

	sortQueries := c.QueryArray("sort")
	sorts := make([]SortField, 0, len(sortQueries))
	for _, item := range sortQueries {
		parts := strings.Split(item, ",")
		field := strings.TrimSpace(parts[0])
		if field == "" {
			continue
		}
		asc := true
		if len(parts) > 1 && strings.EqualFold(strings.TrimSpace(parts[1]), "desc") {
			asc = false
		}
		sorts = append(sorts, SortField{Field: field, Asc: asc})
	}
	if len(sorts) == 0 {
		sorts = append(sorts, SortField{Field: "id", Asc: true})
	}

	return Pageable{Page: page, Size: size, Sort: sorts}, nil
}

func BuildPageMeta(pageable Pageable, total int64) PageMeta {
	totalPages := int(total) / pageable.Size
	if int(total)%pageable.Size != 0 {
		totalPages++
	}

	sortMeta := make([]any, 0, len(pageable.Sort))
	for _, s := range pageable.Sort {
		sortMeta = append(sortMeta, map[string]any{"field": s.Field, "direction": ternary(s.Asc, "asc", "desc")})
	}

	return PageMeta{Page: pageable.Page, Size: pageable.Size, TotalElements: total, TotalPages: totalPages, Sort: sortMeta}
}

func parseTime(input string) (time.Time, error) {
	layouts := []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, input); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported time format")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func ternary(cond bool, yes, no string) string {
	if cond {
		return yes
	}
	return no
}
