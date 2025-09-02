// Package compute provides a high-level client for the Eryph Compute API.
//
// This package wraps the generated API client from compute_api and provides
// additional functionality like automatic authentication, error handling,
// and operation tracking.
//
// Example usage:
//
//	client, err := compute.NewClient()
//	if err != nil {
//		log.Fatal(err)
//	}
//
//	catlets, err := client.ListCatlets(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
package compute