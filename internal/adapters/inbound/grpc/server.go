package grpcinbound

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/aquilia/attempt-service/internal/application"
	"github.com/aquilia/attempt-service/internal/domain"
)

// AttemptGRPC implements attempt.v1.AttemptService via embedded descriptors (no protoc codegen).
type AttemptGRPC struct {
	App   *application.AttemptApplication
	Files *protoregistry.Files
}

// RegisterAttemptService wires unary RPC handlers.
func RegisterAttemptService(s *grpc.Server, srv *AttemptGRPC) {
	desc := &grpc.ServiceDesc{
		ServiceName: "attempt.v1.AttemptService",
		HandlerType: (*AttemptGRPC)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "CreateAttempt", Handler: srv.createAttemptTrampoline},
			{MethodName: "SaveDraft", Handler: srv.saveDraftTrampoline},
			{MethodName: "SubmitAttempt", Handler: srv.submitTrampoline},
			{MethodName: "AbandonAttempt", Handler: srv.abandonTrampoline},
			{MethodName: "GetAttempt", Handler: srv.getTrampoline},
			{MethodName: "ListActiveAttempts", Handler: srv.listTrampoline},
		},
		Streams:  []grpc.StreamDesc{},
		Metadata: "attempt/v1/attempt.proto",
	}
	s.RegisterService(desc, srv)
}

func (x *AttemptGRPC) createAttemptTrampoline(srv interface{}, ctx context.Context, dec func(interface{}) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	md, err := msgDesc(x.Files, "attempt.v1.CreateAttemptRequest")
	if err != nil {
		return nil, err
	}
	in := dynamicpb.NewMessage(md)
	if err := dec(in); err != nil {
		return nil, err
	}
	h := func(ctx context.Context, req interface{}) (interface{}, error) { return x.handleCreateAttempt(ctx, req.(proto.Message)) }
	if ic == nil {
		return h(ctx, in)
	}
	return ic(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/attempt.v1.AttemptService/CreateAttempt"}, h)
}

func (x *AttemptGRPC) saveDraftTrampoline(srv interface{}, ctx context.Context, dec func(interface{}) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	md, err := msgDesc(x.Files, "attempt.v1.SaveDraftRequest")
	if err != nil {
		return nil, err
	}
	in := dynamicpb.NewMessage(md)
	if err := dec(in); err != nil {
		return nil, err
	}
	h := func(ctx context.Context, req interface{}) (interface{}, error) { return x.handleSaveDraft(ctx, req.(proto.Message)) }
	if ic == nil {
		return h(ctx, in)
	}
	return ic(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/attempt.v1.AttemptService/SaveDraft"}, h)
}

func (x *AttemptGRPC) submitTrampoline(srv interface{}, ctx context.Context, dec func(interface{}) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	md, err := msgDesc(x.Files, "attempt.v1.SubmitAttemptRequest")
	if err != nil {
		return nil, err
	}
	in := dynamicpb.NewMessage(md)
	if err := dec(in); err != nil {
		return nil, err
	}
	h := func(ctx context.Context, req interface{}) (interface{}, error) { return x.handleSubmit(ctx, req.(proto.Message)) }
	if ic == nil {
		return h(ctx, in)
	}
	return ic(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/attempt.v1.AttemptService/SubmitAttempt"}, h)
}

func (x *AttemptGRPC) abandonTrampoline(srv interface{}, ctx context.Context, dec func(interface{}) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	md, err := msgDesc(x.Files, "attempt.v1.AbandonAttemptRequest")
	if err != nil {
		return nil, err
	}
	in := dynamicpb.NewMessage(md)
	if err := dec(in); err != nil {
		return nil, err
	}
	h := func(ctx context.Context, req interface{}) (interface{}, error) { return x.handleAbandon(ctx, req.(proto.Message)) }
	if ic == nil {
		return h(ctx, in)
	}
	return ic(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/attempt.v1.AttemptService/AbandonAttempt"}, h)
}

func (x *AttemptGRPC) getTrampoline(srv interface{}, ctx context.Context, dec func(interface{}) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	md, err := msgDesc(x.Files, "attempt.v1.GetAttemptRequest")
	if err != nil {
		return nil, err
	}
	in := dynamicpb.NewMessage(md)
	if err := dec(in); err != nil {
		return nil, err
	}
	h := func(ctx context.Context, req interface{}) (interface{}, error) { return x.handleGet(ctx, req.(proto.Message)) }
	if ic == nil {
		return h(ctx, in)
	}
	return ic(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/attempt.v1.AttemptService/GetAttempt"}, h)
}

func (x *AttemptGRPC) listTrampoline(srv interface{}, ctx context.Context, dec func(interface{}) error, ic grpc.UnaryServerInterceptor) (interface{}, error) {
	md, err := msgDesc(x.Files, "attempt.v1.ListActiveAttemptsRequest")
	if err != nil {
		return nil, err
	}
	in := dynamicpb.NewMessage(md)
	if err := dec(in); err != nil {
		return nil, err
	}
	h := func(ctx context.Context, req interface{}) (interface{}, error) { return x.handleList(ctx, req.(proto.Message)) }
	if ic == nil {
		return h(ctx, in)
	}
	return ic(ctx, in, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/attempt.v1.AttemptService/ListActiveAttempts"}, h)
}

func (x *AttemptGRPC) handleCreateAttempt(ctx context.Context, in proto.Message) (proto.Message, error) {
	p, err := wireToCreateParams(in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	a, replay, err := x.App.CreateAttempt(ctx, p)
	if err != nil {
		return nil, mapErr(err)
	}
	outMD, err := msgDesc(x.Files, "attempt.v1.CreateAttemptResponse")
	if err != nil {
		return nil, err
	}
	am := dynamicpb.NewMessage(mustMsgDesc(x.Files, "attempt.v1.Attempt"))
	if err := attemptToDynamic(am, a); err != nil {
		return nil, err
	}
	amJSON, err := protojson.Marshal(am)
	if err != nil {
		return nil, err
	}
	out := dynamicpb.NewMessage(outMD)
	j := map[string]any{
		"idempotentReplay": replay,
		"attempt":          json.RawMessage(amJSON),
	}
	raw, _ := json.Marshal(j)
	if err := protojson.Unmarshal(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (x *AttemptGRPC) handleSaveDraft(ctx context.Context, in proto.Message) (proto.Message, error) {
	p, err := wireToSaveDraft(in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	snap, err := x.App.SaveDraft(ctx, p)
	if err != nil {
		return nil, mapErr(err)
	}
	outMD, err := msgDesc(x.Files, "attempt.v1.SaveDraftResponse")
	if err != nil {
		return nil, err
	}
	out := dynamicpb.NewMessage(outMD)
	raw, _ := json.Marshal(map[string]any{
		"revision":         snap.Revision,
		"savedAtRfc3339": snap.SavedAt.UTC().Format(time.RFC3339Nano),
	})
	if err := protojson.Unmarshal(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (x *AttemptGRPC) handleSubmit(ctx context.Context, in proto.Message) (proto.Message, error) {
	p, err := wireToSubmit(in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	a, raw, _, err := x.App.SubmitAttempt(ctx, p)
	if err != nil {
		return nil, mapErr(err)
	}
	outMD, err := msgDesc(x.Files, "attempt.v1.SubmitAttemptResponse")
	if err != nil {
		return nil, err
	}
	am := dynamicpb.NewMessage(mustMsgDesc(x.Files, "attempt.v1.Attempt"))
	if err := attemptToDynamic(am, a); err != nil {
		return nil, err
	}
	amJSON, err := protojson.Marshal(am)
	if err != nil {
		return nil, err
	}
	rawVal := 0.0
	if raw != nil {
		rawVal = *raw
	}
	subObj, _ := json.Marshal(map[string]any{
		"answers": json.RawMessage(p.AnswersJSON),
		"score":   rawVal,
	})
	out := dynamicpb.NewMessage(outMD)
	j := map[string]any{
		"attempt":          json.RawMessage(amJSON),
		"submissionJson":   json.RawMessage(subObj),
		"rawScore":         rawVal,
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	if err := protojson.Unmarshal(b, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (x *AttemptGRPC) handleAbandon(ctx context.Context, in proto.Message) (proto.Message, error) {
	p, err := wireToAbandon(in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	a, err := x.App.AbandonAttempt(ctx, p)
	if err != nil {
		return nil, mapErr(err)
	}
	outMD, err := msgDesc(x.Files, "attempt.v1.AbandonAttemptResponse")
	if err != nil {
		return nil, err
	}
	am := dynamicpb.NewMessage(mustMsgDesc(x.Files, "attempt.v1.Attempt"))
	if err := attemptToDynamic(am, a); err != nil {
		return nil, err
	}
	amJSON, err := protojson.Marshal(am)
	if err != nil {
		return nil, err
	}
	out := dynamicpb.NewMessage(outMD)
	raw, _ := json.Marshal(map[string]any{"attempt": json.RawMessage(amJSON)})
	if err := protojson.Unmarshal(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (x *AttemptGRPC) handleGet(ctx context.Context, in proto.Message) (proto.Message, error) {
	id, withDraft, err := wireToGetIDs(in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	a, draft, err := x.App.GetAttempt(ctx, id, withDraft)
	if err != nil {
		return nil, mapErr(err)
	}
	outMD, err := msgDesc(x.Files, "attempt.v1.GetAttemptResponse")
	if err != nil {
		return nil, err
	}
	am := dynamicpb.NewMessage(mustMsgDesc(x.Files, "attempt.v1.Attempt"))
	if err := attemptToDynamic(am, a); err != nil {
		return nil, err
	}
	amJSON, err := protojson.Marshal(am)
	if err != nil {
		return nil, err
	}
	obj := map[string]any{
		"attempt": json.RawMessage(amJSON),
	}
	if draft != nil {
		obj["draftJson"] = string(draft.AnswersJSON)
		obj["draftRevision"] = draft.Revision
	}
	out := dynamicpb.NewMessage(outMD)
	raw, _ := json.Marshal(obj)
	if err := protojson.Unmarshal(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (x *AttemptGRPC) handleList(ctx context.Context, in proto.Message) (proto.Message, error) {
	sid, uid, err := wireToList(in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	list, err := x.App.ListActive(ctx, sid, uid)
	if err != nil {
		return nil, mapErr(err)
	}
	outMD, err := msgDesc(x.Files, "attempt.v1.ListActiveAttemptsResponse")
	if err != nil {
		return nil, err
	}
	arr := make([]json.RawMessage, 0, len(list))
	for i := range list {
		am := dynamicpb.NewMessage(mustMsgDesc(x.Files, "attempt.v1.Attempt"))
		if err := attemptToDynamic(am, &list[i]); err != nil {
			return nil, err
		}
		b, err := protojson.Marshal(am)
		if err != nil {
			return nil, err
		}
		arr = append(arr, b)
	}
	raw, _ := json.Marshal(map[string]any{"attempts": arr})
	out := dynamicpb.NewMessage(outMD)
	if err := protojson.Unmarshal(raw, out); err != nil {
		return nil, err
	}
	return out, nil
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrMaxAttemptsExceeded):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, domain.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrInvalidTransition):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func mustMsgDesc(files *protoregistry.Files, n protoreflect.FullName) protoreflect.MessageDescriptor {
	d, err := msgDesc(files, n)
	if err != nil {
		panic(err)
	}
	return d
}
