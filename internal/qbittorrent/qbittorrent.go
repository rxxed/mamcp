package qbittorrent

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
)

func AddToQbittorrent(torrentID int) error {
	baseURL := os.Getenv("QBITTORRENT_URL")
	username := os.Getenv("QBITTORRENT_USER")
	password := os.Getenv("QBITTORRENT_PASS")
	savePath := os.Getenv("QBITTORRENT_SAVE_PATH")
	mamCookie := os.Getenv("MAM_COOKIE")

	////// download torrent from MAM
	mamDownloadURL := fmt.Sprintf("https://www.myanonamouse.net/tor/download.php?tid=%d", torrentID)
	req, err := http.NewRequest("GET", mamDownloadURL, nil)
	if err != nil {
		return fmt.Errorf("error creating HTTP request: %w", err)
	}
	req.Header.Set("Cookie", fmt.Sprintf("mam_id=%s", mamCookie))
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	mamClient := &http.Client{}
	mamResp, err := mamClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download from MAM: %w", err)
	}
	defer mamResp.Body.Close()

	if mamResp.StatusCode != 200 {
		return fmt.Errorf("MAM returned status %d", mamResp.StatusCode)
	}
	torrentBytes, err := io.ReadAll(mamResp.Body)
	if err != nil {
		return fmt.Errorf("failed to read torrent bytes: %w", err)
	}
	if !bytes.HasPrefix(torrentBytes, []byte("d")) {
		return fmt.Errorf("downloaded content is not a valid torrent file")
	}
	///////

	////// login to qBittorrent
	jar, err := cookiejar.New(nil)
	if err != nil {
		return fmt.Errorf("error creating cookie jar: %w", err)
	}

	qbClient := &http.Client{
		Jar: jar,
	}

	loginURL := fmt.Sprintf("%s/api/v2/auth/login", strings.TrimRight(baseURL, "/"))
	loginData := url.Values{}
	loginData.Set("username", username)
	loginData.Set("password", password)

	resp, err := qbClient.PostForm(loginURL, loginData)
	if err != nil {
		return fmt.Errorf("error logging in: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("qBittorrent login failed with status code %d", resp.StatusCode)
	}

	if len(jar.Cookies(resp.Request.URL)) == 0 {
		return fmt.Errorf("qBittorrent login failed: invalid credentials or no cookie received")
	}
	//////

	///// qbittorrent add torrent
	qbittorrentAddURL := fmt.Sprintf("%s/api/v2/torrents/add", strings.TrimRight(baseURL, "/"))
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("torrents", fmt.Sprintf("%d.torrent", torrentID))
	if err != nil {
		return fmt.Errorf("writer create file error: %w", err)
	}
	_, err = part.Write(torrentBytes)
	if err != nil {
		return fmt.Errorf("file write error: %w", err)
	}
	_ = writer.WriteField("savepath", savePath)
	err = writer.Close()
	if err != nil {
		return fmt.Errorf("writer close error: %w", err)
	}

	uploadReq, err := http.NewRequest("POST", qbittorrentAddURL, body)
	if err != nil {
		return fmt.Errorf("create upload req error: %w", err)
	}

	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())
	/////

	addResp, err := qbClient.Do(uploadReq)
	if err != nil {
		return fmt.Errorf("upload to qBit failed: %w", err)
	}
	defer addResp.Body.Close()

	if addResp.StatusCode != 200 {
		return fmt.Errorf("qBit add failed with status: %d", addResp.StatusCode)
	}

	return nil
}
