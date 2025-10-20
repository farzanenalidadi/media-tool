package http

import (
	"mediaTool/internal/util"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const content = `#EXTM3U
                 #EXT-X-STREAM-INF:PROGRAM-ID=1,BANDWIDTH=480000
                 m3u8/lld/v_645516.m3u8
                `

var restClient Client
var server *httptest.Server

func TestMain(m *testing.M) {
	restClient = NewClient(1 * time.Second)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/hls":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(content))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	code := m.Run()
	server.Close()
	os.Exit(code)
}

func TestGet_Success(t *testing.T) {
	resp, err := restClient.Get(server.URL + "/hls")

	assert.Nil(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, content, resp)
}

func TestGet_Fail(t *testing.T) {
	resp, err := restClient.Get(server.URL + "/error")

	assert.NotNil(t, err)
	assert.Empty(t, resp)
}

func TestGet_Timeout(t *testing.T) {
	resp, err := restClient.Get("https://1.1.1.1:4545" + "/error")

	assert.NotNil(t, err)
	assert.Empty(t, resp)
}

func TestGetAsync_Success(t *testing.T) {
	resp := restClient.GetAsync(server.URL + "/hls")
	response := <-resp
	assert.Nil(t, response.Error)
	assert.NotNil(t, response.Body)
	assert.Equal(t, content, response.Body)
}

func TestGetAsync_Fail(t *testing.T) {
	resp := restClient.GetAsync(server.URL + "/error")
	response := <-resp
	assert.NotNil(t, response.Error)
	assert.Empty(t, response.Body)
}

func TestDownload_Success(t *testing.T) {
	dest := util.TempPathOf(uuid.New().String())
	err := restClient.Download(server.URL+"/hls", dest, false)
	defer os.Remove(dest)
	assert.Nil(t, err)
	assert.NotNil(t, dest)
	file, _ := os.ReadFile(dest)
	assert.Equal(t, content, string(file))
}

func TestDownload_DestFileExists(t *testing.T) {
	dest := util.TempPathOf(uuid.New().String())
	os.Create(dest)
	defer os.Remove(dest)
	err := restClient.Download(server.URL+"/hls", dest, false)
	assert.NotNil(t, err)

	err = restClient.Download(server.URL+"/hls", dest, true)
	assert.Nil(t, err)
}

func TestDownload_InvalidUrl(t *testing.T) {
	dest := util.TempPathOf(uuid.New().String())
	defer os.Remove(dest)
	err := restClient.Download("ftp://127.0.0.1:5678"+"/hls", dest, false)
	assert.NotNil(t, err)
}

func TestDownload_Timeout(t *testing.T) {
	dest := util.TempPathOf(uuid.New().String())
	defer os.Remove(dest)
	err := restClient.Download("http://1.1.1.1:5674"+"/hls", dest, false)
	assert.NotNil(t, err)
}
