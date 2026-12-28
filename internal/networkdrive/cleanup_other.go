//go:build !windows

package networkdrive

func listConnectedResources() ([]ConnectedResource, error) {
	return []ConnectedResource{}, nil
}

func cancelNetworkConnection(target string, force bool) (bool, error) {
	return false, nil
}
