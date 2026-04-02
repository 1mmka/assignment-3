package client

import (
	"fmt"
	"net/http"
)

type DoctorClient struct {
	baseURL string
}

func NewDoctorClient(baseURL string) *DoctorClient {
	return &DoctorClient{baseURL: baseURL}
}

func (c *DoctorClient) CheckDoctorExists(doctorID string) (bool, error) {
	url := fmt.Sprintf("%s/doctors/%s", c.baseURL, doctorID)

	resp, err := http.Get(url)
	if err != nil {
		return false, fmt.Errorf("doctor service is unavailable")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, nil
	}

	return false, nil
}
