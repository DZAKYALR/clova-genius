// Package edition holds the product name and version that the installer shows
// and writes into its logs and backup metadata. Keeping them in one place means
// a version bump cannot leave half the UI claiming the previous release.
package edition

// Version is the firmware/installer release version.
const Version = "1.2.1"

// Name is the display name used in the GUI, the logs and the backup metadata.
// "offline" marks this as the internal candidate that has not been validated on
// physical hardware; the public v1.2.1 Tier 4 package is a different build.
const Name = "Clova Xiaozhi Edition v" + Version + " Universal RC2 (offline)"
