package tests

import (
	"context"
	"testing"

	"SambaClient/internal/sambagroups"
)

func TestListSambaGroupsHidesNobodyNfsnobodyAndNogroup(t *testing.T) {
	runner := &fakeGroupRunner{
		outputs: map[string]string{
			"getent group": "root:x:0:\nnogroup:x:65534:\nnobody:x:65534:\nnfsnobody:x:65534:\ndevteam:x:1001:alice\n",
			"getent passwd": "root:x:0:0::/root:/bin/bash\nnobody:x:65534:65534::/:/usr/sbin/nologin\nalice:x:1001:1001::/home/alice:/bin/bash\n",
		},
	}

	groups, err := sambagroups.List(context.Background(), runner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(groups) != 1 || groups[0].Name != "devteam" {
		t.Fatalf("expected only devteam group (nobody/nfsnobody/nogroup/65534 hidden), got %+v", groups)
	}
}
