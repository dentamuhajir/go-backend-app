package request

import "time"

type UpdateProfileRequest struct {
	UserId        uint      `json:"user_id"`
	FullName      string    `json:"full_name"`
	NIK           string    `json:"nik"`
	BirthDate     time.Time `json:"birth_date"`
	MartialStatus string    `json:"martial_status"`
	Address       string    `json:"address"`
	NPWP          string    `json:"npwp"`
}
