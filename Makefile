test:
	go test ./... -v

# The guest side of vmtest compiles only with the VM guest tag.
test-guest:
	go test -tags ebitenginevmguest ./vmtest/guest/...

# End-to-end: build cmd/vmtest, play examples/vmguest's smoke script through
# it, and run vmtest check on the example. Needs a window server.
vmtest-e2e:
	MLGE_VMTEST_E2E=1 go test -count=1 -run TestEndToEnd -v ./vmtest/
