package colorfulstage

import (
	"context"
	"reflect"
	"testing"
)

const ageInfoPattern = "GET /user/na/{id}/legal/ageinfo"

func TestGetAgeInfoRequestsOwnIDAndDecodes(t *testing.T) {
	// Key order and wire widths as the live server sends them: the year as uint16, the rest as fixints.
	c, got := serveSignedIn(t, map[string]any{
		"userId": int64(100000000000001), "yearOfBirth": uint16(2000), "monthOfBirth": int8(2),
		"dayOfBirth": int8(29), "age": int8(26),
	}, ageInfoPattern)

	resp, err := c.GetAgeInfo(context.Background())
	if err != nil {
		t.Fatalf("GetAgeInfo: %v", err)
	}
	if got.uri != "/user/na/100000000000001/legal/ageinfo" {
		t.Errorf("path = %q, want the na route with the signed-in account's id", got.uri)
	}
	want := AgeInfoResponse{
		UserID: 100000000000001, YearOfBirth: new(2000), MonthOfBirth: new(2), DayOfBirth: new(29), Age: new(26),
	}
	if !reflect.DeepEqual(resp, want) {
		t.Errorf("age info = %+v, want %+v", resp, want)
	}
}
