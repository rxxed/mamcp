package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rxxed/mamcp/internal/mam"
	"github.com/rxxed/mamcp/internal/qbittorrent"
)

func CreateServer() *server.MCPServer {
	s := server.NewMCPServer("MyAnonamouse_MCP", "0.0.1", server.WithToolCapabilities(false))

	searchTool := mcp.NewTool("myanonamouse_search",
		mcp.WithDescription("Search book on MyAnonamouse"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("Name of the book (you can also append the author's name)"),
		),
	)
	downloadTool := mcp.NewTool("qbittorrent_download",
		mcp.WithDescription("Trigger torrent download on Qbittorrent"),
		mcp.WithString("torrent_id",
			mcp.Required(),
			mcp.Description("ID of the MyAnonamouse torrent file."),
		),
	)

	s.AddTool(searchTool, searchHandler)
	s.AddTool(downloadTool, downloadHandler)
	return s
}

func searchHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	query, err := request.RequireString("query")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	resp, err := mam.Search(query)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	responseForLLM := makeMCPSearchResponse(resp)

	respAsJSON, err := json.Marshal(responseForLLM)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	toolResult, err := mcp.NewToolResultJSON(string(respAsJSON))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return toolResult, nil
}

func downloadHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	torrentID, err := request.RequireInt("torrent_id")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if err = qbittorrent.AddToQbittorrent(torrentID); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Torrent ID %d successfully downloaded!", torrentID)), nil
}

type MCPSearchResponse struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	Narrator  string `json:"narrator"`
	TorrentID int    `json:"torrent_id"`
	IsVIP     bool   `json:"is_vip"`
	Size      string `json:"size"`
	Filetypes string `json:"filetypes"`
	Category  string `json:"category"`
}

func makeMCPSearchResponse(searchResponse mam.SearchResponse) []MCPSearchResponse {
	results := make([]MCPSearchResponse, len(searchResponse.Data))
	for i, torrent := range searchResponse.Data {
		results[i] = MCPSearchResponse{
			Title:     torrent.Title,
			Author:    torrent.AuthorInfo,
			Narrator:  torrent.NarratorInfo,
			TorrentID: torrent.ID,
			IsVIP:     torrent.VIP == 1,
			Size:      torrent.Size,
			Filetypes: torrent.Filetypes,
			Category:  torrent.Catname,
		}
	}

	return results
}
