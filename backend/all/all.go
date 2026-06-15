// Package all imports all the backends
package all

import (
	// MINIMAL BUILD (Spyced Concepts s3-only fork): only S3 (+ local) is registered.
	// The other ~68 backends — and their cloud-SDK dependency trees (Azure, GCP,
	// Oracle, Dropbox, Storj, Proton, …) — are stripped to shrink the supply-chain /
	// attack surface. Upstream registers all backends here.
	_ "github.com/rclone/rclone/backend/local"
	_ "github.com/rclone/rclone/backend/s3"
)
