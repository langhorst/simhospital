# HL7v2 reference schemas

Each folder holds the auto-generated schema for one HL7v2 version. These files
are kept for reference only and are not compiled: they depend on the data types
defined in `pkg/hl7`, so they carry a `//go:build ignore` constraint.

The schema that Simulated Hospital actually uses is `pkg/hl7/schema.go`.
