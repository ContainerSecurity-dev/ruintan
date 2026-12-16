package local

import (
	"context"

	"github.com/docker/sandbox-sdk/go"
)

type fakeHandle struct {
	info     sandbox.SandboxInfo
	startErr error
	stopErr  error
	starts   int
	stops    int
}

func (f *fakeHandle) ID() string {
	return f.info.ID
}

func (f *fakeHandle) Info() sandbox.SandboxInfo {
	return f.info
}

func (f *fakeHandle) Start(context.Context, ...sandbox.CallOption) error {
	f.starts++
	return f.startErr
}

func (f *fakeHandle) Stop(context.Context, ...sandbox.CallOption) error {
	f.stops++
	return f.stopErr
}

type fakeClient struct {
	listHandles []sandboxHandle
	listErr     error
	listOpts    []sandbox.ListSandboxesOptions

	getHandle sandboxHandle
	getID     string
	getErr    error

	createHandle sandboxHandle
	createName   string
	createErr    error

	deleteID  string
	deleteErr error
}

func (f *fakeClient) List(_ context.Context, opts sandbox.ListSandboxesOptions) ([]sandboxHandle, error) {
	f.listOpts = append(f.listOpts, opts)
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.listHandles, nil
}

func (f *fakeClient) Get(_ context.Context, id string) (sandboxHandle, error) {
	f.getID = id
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.getHandle, nil
}

func (f *fakeClient) Create(_ context.Context, displayName string) (sandboxHandle, error) {
	f.createName = displayName
	if f.createErr != nil {
		return nil, f.createErr
	}
	return f.createHandle, nil
}

func (f *fakeClient) Delete(_ context.Context, id string) error {
	f.deleteID = id
	return f.deleteErr
}
