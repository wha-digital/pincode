package pincode

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/spf13/cast"
	helper "github.com/wha-digital/whabit-backend-helper"
	_util_request "github.com/wha-digital/whabit-backend-resty"
)

/* PINCODE */
var (
	PINCODE_ENDPOINT_CREATE_SALT          = helper.GetENV("PINCODE_ENDPOINT_CREATE_SALT", "/createSalt")
	PINCODE_ENDPOINT_AUTHENTICATE_PINCODE = helper.GetENV("PINCODE_ENDPOINT_AUTHENTICATE_PINCODE", "/authenticate")
	PINCODE_ENDPOINT_SET_PINCODE          = helper.GetENV("PINCODE_ENDPOINT_SET_PINCODE", "/setPincode")
	PINCODE_ENDPOINT_UNLOCK_PINCODE       = helper.GetENV("PINCODE_ENDPOINT_UNLOCK_PINCODE", "/unblockPincode")
	PINCODE_ENDPOINT_REMOVE_PINCODE       = helper.GetENV("PINCODE_ENDPOINT_REMOVE_PINCODE", "/removePincode")
	PINCODE_ENDPOINT_REMOVE_BIOAUTH       = helper.GetENV("PINCODE_ENDPOINT_REMOVE_BIOAUTH", "/removeToken")
	PINCODE_ENDPOINT_STATUS               = helper.GetENV("PINCODE_ENDPOINT_STATUS", "/status")
)

type SaltResponse struct {
	Username      string `json:"username"`
	SaltRequestId string `json:"salt_request_id"`
	Salt          string `json:"salt"`
	CreatedAt     string `json:"created_at"`
	ExpiredAt     string `json:"expired_at"`
}

type AuthenticatePincode struct {
	AuthenticationType string              `json:"authentication_type"`
	AuthenticationData *AuthenticationData `json:"authentication_data"`
	SaltRequestId      string              `json:"salt_request_id"`
	Salt               string              `json:"salt"`
	Username           string              `json:"username"`
	IpAddress          string              `json:"ip_address"`
}

type AuthenticationData struct {
	Pincode string `json:"pincode"`
}

type AuthenticateBioAuth struct {
	AuthenticationType    string                 `json:"authentication_type"`
	AuthenticationBioData *AuthenticationBioData `json:"authentication_data"`
	SaltRequestId         string                 `json:"salt_request_id"`
	Salt                  string                 `json:"salt"`
	Username              string                 `json:"username"`
	IpAddress             string                 `json:"ip_address"`
}

type AuthenticationBioData struct {
	Pincode    string  `json:"pincode"`
	DeviceData *Divice `json:"device_data"`
}

type Divice struct {
	DeviceID         string `json:"device_id"`
	DeviceVendor     string `json:"device_vendor"`
	DeviceIdentifier string `json:"device_identifier"`
	DeviceName       string `json:"device_name"`
}

type BioAuth struct {
	AuthenticationType    string   `json:"authentication_type"`
	AuthenticationBioData *BioData `json:"authentication_data"`
	SaltRequestId         string   `json:"salt_request_id"`
	Salt                  string   `json:"salt"`
	Username              string   `json:"username"`
	IpAddress             string   `json:"ip_address"`
}

type BioData struct {
	DeviceID string `json:"device_id"`
	Token    string `json:"token"`
}

type PincodeStatus struct {
	Pincode *StatusPincode `json:"pincode"`
	Token   *BioToken      `json:"token"`
}

type StatusPincode struct {
	IsSet           bool   `json:"is_set"`
	IsBlocked       bool   `json:"is_blocked"`
	TryLeft         int    `json:"try_left"`
	HaveFailedLogin bool   `json:"have_failed_login"`
	CreatedAt       string `json:"created_at"`
}

type BioToken struct {
	IsSet   bool `json:"is_set"`
	Devices []struct {
		DeviceID         string `json:"device_id"`
		DeviceVendor     string `json:"device_vendor"`
		DeviceIdentifier string `json:"device_identifier"`
		DeviceName       string `json:"device_name"`
		CreatedAt        string `json:"created_at"`
	} `json:"devices"`
}

type PinCodeClient struct {
	restyClient *_util_request.Client
}

/*
ENV PATH AVLIBLE ที่เป็น default
	PINCODE_ENDPOINT_CREATE_SALT = "/createSalt"
	PINCODE_ENDPOINT_AUTHENTICATE_PINCODE = "/authenticate"
	PINCODE_ENDPOINT_SET_PINCODE = "/setPincode"
	PINCODE_ENDPOINT_UNLOCK_PINCODE = "/unblockPincode"
	PINCODE_ENDPOINT_REMOVE_PINCODE = "/removePincode"
	PINCODE_ENDPOINT_REMOVE_BIOAUTH = "/removeToken"
	PINCODE_ENDPOINT_STATUS = "/status"
*/

func NewPinCodeClient(token string, hostURL string, debug bool) *PinCodeClient {
	pinCodeClient := new(PinCodeClient)
	pinCodeClient.restyClient = _util_request.New(hostURL, debug)
	pinCodeClient.restyClient.GetRestyClient().SetHeader("Authorization", fmt.Sprintf("Bearer %s", token))
	// return c
	return pinCodeClient
}

/*ขอ salt สำหรับทำ hash*/
func (p PinCodeClient) CreateSalt(username string) (*SaltResponse, error) {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_CREATE_SALT

	body := map[string]interface{}{
		"username": username,
	}

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(body).
		Post(url)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() >= 502 {
		return nil, fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode() >= 400 {
		return nil, errors.New(cast.ToString(respBody["message"]))
	}

	var response interface{}
	json.Unmarshal(resp.Body(), &response)

	var saltResponse = new(SaltResponse)
	bu, _ := json.Marshal(response.(map[string]interface{})["data"])
	json.Unmarshal(bu, &saltResponse)

	return saltResponse, nil
}

/*สำหรับ setpincode และ reset pincode ใหม่*/
func (p PinCodeClient) SetPinCode(username, pincode string) error {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_SET_PINCODE

	body := map[string]interface{}{
		"username": username,
		"pincode":  pincode,
	}

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(body).
		Post(url)
	if err != nil {
		return err
	}

	if resp.StatusCode() >= 502 {
		return fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode() >= 400 {
		return errors.New(cast.ToString(respBody["message"]))
	}

	return nil
}

/*สำหรับ verify pincode*/
func (p PinCodeClient) AuthenticatePin(authPincode *AuthenticatePincode) (int, int, error) {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_AUTHENTICATE_PINCODE

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(authPincode).
		Post(url)
	if err != nil {
		return resp.StatusCode(), 0, err
	}

	if resp.StatusCode() >= 502 {
		return resp.StatusCode(), 0, fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return http.StatusInternalServerError, 0, err
	}

	if resp.StatusCode() >= 400 {
		if resp.StatusCode() == 401 {
			if respBody["message"].(string) != "Invalid salt_request_id" {
				return resp.StatusCode(), int(respBody["data"].(map[string]interface{})["try_left"].(float64)), errors.New(cast.ToString(respBody["message"]))
			}
		}
		return resp.StatusCode(), 0, errors.New(cast.ToString(respBody["message"]))
	}

	return resp.StatusCode(), 0, nil
}

/*สำหรับ สร้าง bio*/
func (p PinCodeClient) CreateBioAuth(authBioAuth *AuthenticateBioAuth) (int, string, error) {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_AUTHENTICATE_PINCODE + "?createToken=true"

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(authBioAuth).
		Post(url)
	if err != nil {
		return resp.StatusCode(), "", err
	}

	if resp.StatusCode() >= 502 {
		return resp.StatusCode(), "", fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return http.StatusInternalServerError, "", err
	}

	if resp.StatusCode() >= 400 {
		return resp.StatusCode(), "", errors.New(cast.ToString(respBody["message"]))
	}

	return resp.StatusCode(), respBody["data"].(map[string]interface{})["token"].(string), nil
}

/*สำหรับ verify bio*/
func (p PinCodeClient) AuthBioAuth(bioAuth *BioAuth) (int, error) {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_AUTHENTICATE_PINCODE
	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(bioAuth).
		Post(url)
	if err != nil {
		return resp.StatusCode(), err
	}

	if resp.StatusCode() >= 502 {
		return resp.StatusCode(), fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if resp.StatusCode() >= 400 {
		return resp.StatusCode(), errors.New(cast.ToString(respBody["message"]))
	}

	return resp.StatusCode(), nil
}

/*สำหรับ แก้ lock pin*/
func (p PinCodeClient) UnlockPincode(username string) error {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_UNLOCK_PINCODE

	body := map[string]interface{}{
		"username": username,
	}

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(body).
		Post(url)
	if err != nil {
		return err
	}

	if resp.StatusCode() >= 502 {
		return fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return err
	}

	if resp.StatusCode() >= 400 {
		return errors.New(cast.ToString(respBody["message"]))
	}

	return nil
}

/*สำหรับ เช็ค status pincode*/
func (p PinCodeClient) GetStatus(username string) (int, *PincodeStatus, error) {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_STATUS + "?username=" + username

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		Get(url)
	if err != nil {
		return resp.StatusCode(), nil, err
	}

	if resp.StatusCode() >= 502 {
		return resp.StatusCode(), nil, fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}

	if resp.StatusCode() >= 400 {
		return resp.StatusCode(), nil, errors.New(cast.ToString(respBody["message"]))
	}

	var pincodeResponse = new(PincodeStatus)
	bu, _ := json.Marshal(respBody["data"])
	json.Unmarshal(bu, &pincodeResponse)

	return resp.StatusCode(), pincodeResponse, nil
}

/*สำหรับ ลบ pincode*/
func (p PinCodeClient) RemovePincode(username string) (int, error) {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_REMOVE_PINCODE

	body := map[string]interface{}{
		"username": username,
	}

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(body).
		Post(url)
	if err != nil {
		return resp.StatusCode(), err
	}

	if resp.StatusCode() >= 502 {
		return resp.StatusCode(), fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if resp.StatusCode() >= 400 {
		return resp.StatusCode(), errors.New(cast.ToString(respBody["message"]))
	}

	return resp.StatusCode(), nil
}

/*สำหรับ ลบ bioauth*/
func (p PinCodeClient) DeleteBioAuth(staffId, diviceId string) (int, error) {
	url := p.restyClient.GetHost() + PINCODE_ENDPOINT_REMOVE_BIOAUTH

	body := map[string]interface{}{
		"device_id": diviceId,
		"username":  staffId,
	}

	resp, err := p.restyClient.GetRestyClient().SetAllowGetMethodPayload(true).R().
		SetBody(body).
		Post(url)
	if err != nil {
		return resp.StatusCode(), err
	}

	if resp.StatusCode() >= 502 {
		return resp.StatusCode(), fmt.Errorf("can't connect on host %s", p.restyClient.GetHost())
	}

	respBody, err := _util_request.GetBodyJSON(resp)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	if resp.StatusCode() >= 400 {
		return resp.StatusCode(), errors.New(cast.ToString(respBody["message"]))
	}

	return resp.StatusCode(), nil
}
