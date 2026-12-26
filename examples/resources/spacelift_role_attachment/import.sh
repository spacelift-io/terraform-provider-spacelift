# API, FLOWS, IDP, STACK, and USER are literal type prefixes (not placeholders).
# Replace only $ROLE_ATTACHMENT_ID with the role attachment ID (ULID).
terraform import spacelift_role_attachment.api_key_attachment API/$ROLE_ATTACHMENT_ID

terraform import spacelift_role_attachment.flows_project_attachment FLOWS/$ROLE_ATTACHMENT_ID

terraform import spacelift_role_attachment.idp_group_attachment IDP/$ROLE_ATTACHMENT_ID

terraform import spacelift_role_attachment.stack_attachment STACK/$ROLE_ATTACHMENT_ID

terraform import spacelift_role_attachment.user_attachment USER/$ROLE_ATTACHMENT_ID