package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// workspaceMoveError is a move step's refusal, with what the other server said.
func workspaceMoveError(response *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	answer := struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}{}
	_ = json.Unmarshal(body, &answer)
	refusal := answer.Error
	if refusal.Message == "" {
		refusal.Message = response.Status
	}
	if refusal.Code == errorCodeWorkspaceMoveCodeInvalid {
		return fmt.Errorf("%w: %s", errWorkspaceMoveCodeRefused, refusal.Message)
	}
	return errors.New(strings.TrimSpace(refusal.Code + " " + refusal.Message))
}

// errorCodeWorkspaceMoveTooLarge is a move the new server refused as more
// than one of its requests takes: its people and their pairs, which the
// move's last request carries, the rest going apart as files.
const errorCodeWorkspaceMoveTooLarge = "LEAFEN_WORKSPACE_MOVE_TOO_LARGE"

// workspaceMoveRefusalCode is what a move that a step's refusal stopped says
// to its owner: that it was too large where the new server said so.
func workspaceMoveRefusalCode(response *http.Response) string {
	if response.StatusCode == http.StatusRequestEntityTooLarge {
		return errorCodeWorkspaceMoveTooLarge
	}
	return errorCodeWorkspaceMoveFailed
}
