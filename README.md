# mamcp

minimal mcp server for myanonamouse search + qbittorrent integration.
search for torrents and trigger downloads directly from claude or any mcp client.

## setup
```bash
# set env vars
export MAM_COOKIE=your_mam_session_cookie
export QBITTORRENT_URL=http://localhost:8080  # qbittorrent web ui
export QBITTORRENT_USER=admin
export QBITTORRENT_PASS=adminpass
export QBITTORRENT_SAVE_PATH=/path/to/torrent/files

# run
go run main.go
```

## getting your myanonamouse session cookie
- log in to myanonamouse.net
- go to profile -> preferences -> security
- create a session and copy the session cookie (MAM_COOKIE)

## mcp configuration
add to your mcp client config (e.g. claude desktop):
```json
{
  "mcpServers": {
    "torrents": {
      "command": "/path/to/mamcp",
      "args": []
    }
  }
}
```

## tools
- `myanonamouse_search(query)` - searches tracker, returns results
- `qbittorrent_download(torrent_id)` - adds torrent to qbittorrent
