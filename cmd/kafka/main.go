package main

import (
	"log"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
	"github.com/srujan964/go-dist-sys-challenge/internal/node"
)

func main() {
	n := maelstrom.NewNode()
	kv := maelstrom.NewSeqKV(n)
	node := node.CreateNode(n, kv)

	n.Handle("send", node.HandleSend)
	n.Handle("poll", node.Poll)
	n.Handle("commit_offsets", node.CommitOffsets)
	n.Handle("list_committed_offsets", node.ListCommittedOffsets)

	if err := n.Run(); err != nil {
		log.Fatal(err)
	}

	node.Shutdown()
}
