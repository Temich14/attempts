package grpcinbound

import (
	_ "embed"
	"fmt"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

//go:embed attempt.fds
var attemptFDSBytes []byte

// LoadFiles parses the embedded FileDescriptorSet used by the gRPC adapter.
func LoadFiles() (*protoregistry.Files, error) {
	var fds descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(attemptFDSBytes, &fds); err != nil {
		return nil, err
	}
	return protodesc.NewFiles(&fds)
}

func msgDesc(files *protoregistry.Files, name protoreflect.FullName) (protoreflect.MessageDescriptor, error) {
	d, err := files.FindDescriptorByName(name)
	if err != nil {
		return nil, err
	}
	md, ok := d.(protoreflect.MessageDescriptor)
	if !ok {
		return nil, fmt.Errorf("descriptor %q is not a message type", name)
	}
	return md, nil
}
