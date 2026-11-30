package node

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"sync/atomic"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

type Send struct {
	Type    string `json:"type"`
	Key     string `json:"key"`
	Message int    `json:"msg"`
}

type SendOk struct {
	Type   string `json:"type"`
	Offset int64  `json:"offset"`
}

type Poll struct {
	Type    string           `json:"type"`
	Offsets map[string]int64 `json:"offsets"`
}

type OffsetPair [2]int64
type PollOk struct {
	Type     string                  `json:"type"`
	Messages map[string][]OffsetPair `json:"msgs"`
}

type CommitOffset struct {
	Type    string           `json:"type"`
	Offsets map[string]int64 `json:"offsets"`
}

type CommitOffsetOk struct {
	Type string `json:"type"`
}

type ListCommittedOffsets struct {
	Type string   `json:"type"`
	Keys []string `json:"keys"`
}

type ListCommittedOffsetsOk struct {
	Type    string           `json:"type"`
	Offsets map[string]int64 `json:"offsets"`
}

type KeyInfo struct {
	values       []OffsetPair
	latestOffset int64
	latestCommit int64
}

type Kafka struct {
	offset atomic.Int64
	log    map[string]*KeyInfo
}

func NewKafka(start int64) *Kafka {
	log := &Kafka{
		log: make(map[string]*KeyInfo),
	}
	log.offset.Store(start)
	return log
}

// Append `value` to `key`'s log, if it exists.
// Otherwise, it creates a new log for `key`.
// Returns the offset of the latest value appended to `key`.
func (l *Kafka) Append(key string, value int64) int64 {
	existing, exists := l.log[key]
	if !exists {
		offset := l.offset.Add(1)
		log := []OffsetPair{
			[2]int64{offset, value},
		}
		l.log[key] = &KeyInfo{
			values:       log,
			latestOffset: offset,
		}
		return offset
	}

	offset := l.offset.Add(1)
	pair := [2]int64{offset, value}
	existing.values = append(existing.values, pair)
	existing.latestOffset = offset

	return offset
}

// Returns the contents of `key`'s log starting from `offset`.
// The returned slice is empty if the key does not exist
// or if the provided offset is invalid.
func (l *Kafka) FromOffset(key string, offset int64) []OffsetPair {
	info, exists := l.log[key]
	if !exists || info.latestOffset < offset {
		return []OffsetPair{}
	}

	pos := sort.Search(len(info.values), func(i int) bool {
		return len(info.values[i]) == 2 &&
			offset <= info.values[i][0]
	})
	return info.values[pos:]
}

func (l *Kafka) Commit(key string, commitOffset int64) bool {
	info, exists := l.log[key]
	if !exists || info.latestOffset < commitOffset {
		return false
	}

	if !slices.ContainsFunc(info.values, func(pair OffsetPair) bool {
		return pair[0] == commitOffset
	}) {
		return false
	}

	info.latestCommit = commitOffset
	return true
}

func (l *Kafka) Committed(key string) int64 {
	info, exists := l.log[key]
	if !exists {
		return 0
	}
	return info.latestCommit
}

func extractBody[T any](msg maelstrom.Message, body *T) error {
	if err := json.Unmarshal(msg.Body, body); err != nil {
		return fmt.Errorf("Unable to decode body")
	}
	return nil
}

func (n *Node) HandleSend(msg maelstrom.Message) error {
	var body Send
	if err := extractBody(msg, &body); err != nil {
		return err
	}
	offset := n.log.Append(body.Key, int64(body.Message))

	return n.maelstromNode.Reply(msg, SendOk{
		Type:   "send_ok",
		Offset: offset,
	})
}

func (n *Node) Poll(msg maelstrom.Message) error {
	var body Poll
	if err := extractBody(msg, &body); err != nil {
		return err
	}

	messages := make(map[string][]OffsetPair)
	for key, offset := range body.Offsets {
		v := n.log.FromOffset(key, offset)
		if len(v) == 0 {
			continue
		}
		messages[key] = v
	}

	return n.maelstromNode.Reply(msg, PollOk{
		Type:     "poll_ok",
		Messages: messages,
	})
}

func (n *Node) CommitOffsets(msg maelstrom.Message) error {
	var body CommitOffset
	if err := extractBody(msg, &body); err != nil {
		return err
	}

	for key, offset := range body.Offsets {
		n.log.Commit(key, offset)
	}

	return n.maelstromNode.Reply(msg, CommitOffsetOk{
		Type: "commit_offsets_ok",
	})
}

func (n *Node) ListCommittedOffsets(msg maelstrom.Message) error {
	var body ListCommittedOffsets
	if err := extractBody(msg, &body); err != nil {
		return err
	}

	commits := make(map[string]int64)
	for _, key := range body.Keys {
		offset := n.log.Committed(key)
		if offset > 0 {
			commits[key] = offset
		}
	}
	return n.maelstromNode.Reply(msg, ListCommittedOffsetsOk{
		Type:    "list_committed_offsets_ok",
		Offsets: commits,
	})
}
