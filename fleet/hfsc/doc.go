// Package hfsc is the fleet's large-content engine: a content-addressed,
// TTL-bounded object store with publications (0044-MADR, sections 3 to 6).
//
// A Store owns one instance directory under a namespace root. Every file
// operation goes through an os.Root on that directory; objects are committed
// by the journaled protocol of section 4 and published under opaque random
// IDs; retention, quotas and lazy sweeping follow section 5, with the class
// defaults of section 6 (DefaultPolicies, DefaultQuota).
//
// Importing the package has no side effects. DefaultRoot reads the
// environment only when the host calls it.
package hfsc
