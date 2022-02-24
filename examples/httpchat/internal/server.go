package internal

import (
	"context"
	"log"
	"sync"

	"github.com/fullstorydev/protoc-gen-typescript/examples/httpchat"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	httpchat.UnimplementedChatServer

	mu      sync.RWMutex
	chatLog []*httpchat.Event
}

func (s *Server) Send(_ context.Context, req *httpchat.SendRequest) (*emptypb.Empty, error) {
	if req.Who == "" {
		return nil, status.Error(codes.InvalidArgument, "missing who")
	}
	if req.What == "" {
		return nil, status.Error(codes.InvalidArgument, "missing what")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.chatLog = append(s.chatLog, &httpchat.Event{
		Who:  req.Who,
		What: req.What,
		When: timestamppb.Now(),
	})
	log.Printf("%s: %s", req.Who, req.What)
	return &emptypb.Empty{}, nil
}

func (s *Server) Fetch(_ context.Context, req *httpchat.FetchRequest) (*httpchat.FetchResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var ret []*httpchat.Event
	if req.Since == nil {
		// entire log
		ret = s.chatLog
	} else {
		// find the correct slice, if any
		for i, e := range s.chatLog {
			if !e.When.AsTime().Before(req.Since.AsTime()) {
				ret = s.chatLog[i:]
				break
			}
		}
	}

	return &httpchat.FetchResponse{
		ServerTime: timestamppb.Now(),
		Event:      ret,
	}, nil
}

var _ httpchat.ChatServer = (*Server)(nil)
