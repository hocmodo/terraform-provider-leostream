# Copyright (c) HashiCorp, Inc.

resource "leostream_policy" "default" {
  name  = "default_policy"
  notes = "Policy managed by Terraform"
}

output "leostream_policy" {
  value = leostream_policy.default
}
