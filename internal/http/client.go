package http

import (
	"errors"
	"fmt"
	"io"
	"mediaTool/internal/util"
	"net/http"
	"os"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"
)

type RestResponse struct {
	Body  string
	Error error
}

type Client interface {
	Get(url string) (response string, err error)
	Download(url string, dest string, ignoreIfExists bool) (err error)
	GetAsync(url string) <-chan RestResponse
}

type client struct {
	httpClient *http.Client
}

func NewClient(timeout time.Duration) Client {
	return &client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *client) Get(url string) (response string, err error) {

	log.Info("Start making a GET request to ", url)

	resp, err := c.httpClient.Get(url)

	if err != nil {
		log.Error("Error getting url: ", url)
		return "", err
	}

	defer util.Close(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Error("Got a non-200 status code: ", resp.StatusCode, ", url: ", url)
		return "", fmt.Errorf("GET request failed: %s", resp.Status)
	}

	var sb strings.Builder
	_, err = io.Copy(&sb, resp.Body)
	if err != nil {
		return "", err
	}

	return sb.String(), nil
}

func (c *client) GetAsync(url string) <-chan RestResponse {
	result := make(chan RestResponse, 1)

	go func() {
		defer close(result)
		response, err := c.Get(url)
		result <- RestResponse{Body: response, Error: err}
	}()

	return result
}

func (c *client) Download(url string, dest string, successIfExists bool) (err error) {
	if util.FileExists(dest) {
		if !successIfExists {
			return errors.New("file already exists in destination")
		} else {
			log.Info("File already exists in destination, skipping download")
			return nil
		}
	}

	if !util.ValidHttpUrl(url) {
		return errors.New("invalid http url")
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer util.Close(resp.Body)

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer util.Close(out)

	_, err = io.Copy(out, resp.Body)
	return err
}
