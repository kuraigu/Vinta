//go:build !devtest

// Package devtest provides no-op stubs in production builds so generated
// TypeScript bindings remain valid without compiling test execution helpers.
package devtest

// DevTest is an empty stub in non-devtest builds.
type DevTest struct{}

// NewDevTest returns a no-op DevTest stub.
func NewDevTest() *DevTest {
	return &DevTest{}
}

// SendTestNotification is a no-op in non-devtest builds.
func (d *DevTest) SendTestNotification() {}

// SendTestLongMessageToast is a no-op in non-devtest builds.
func (d *DevTest) SendTestLongMessageToast() {}

// SendTestNoTitleToast is a no-op in non-devtest builds.
func (d *DevTest) SendTestNoTitleToast() {}

// SendTestBadge is a no-op in non-devtest builds.
func (d *DevTest) SendTestBadge(_ string) {}
