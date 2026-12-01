---
id: devops-cloud-005
slug: cloud-networking-and-iam
title: Cloud networking & IAM
topic: devops-cloud
format: quiz
level: mid
tags: [vpc, iam, security, aws]
estimated_minutes: 3
questions:
  - prompt: Instances in a private subnet need to download OS updates from the internet but must not accept inbound connections. What do you add?
    kind: mcq
    options: ["A NAT gateway", "A public IP on each instance", "An internet gateway route in the private subnet", "A VPN"]
    answer: "A NAT gateway"
    explanation: >-
      A NAT gateway in a public subnet lets private instances open outbound connections while staying
      unreachable from outside. An internet gateway route or public IPs would expose the instances
      to inbound traffic too.
  - prompt: Which principle says each role should get only the permissions it actually needs?
    kind: short
    answer: "least privilege"
    accept: ["principle of least privilege", "polp"]
    explanation: >-
      Least privilege limits the blast radius when credentials leak or code misbehaves. Scope
      policies to specific actions and resources, avoid wildcards like `s3:*` on `*`, and use access
      analysers to trim permissions that are never used.
  - prompt: An application on a VM or container needs to read from an S3 bucket. What is the recommended way to give it credentials?
    kind: mcq
    options:
      - "Attach an IAM role to the instance or workload"
      - "Put an access key in an environment file in the image"
      - "Use the root account's key"
      - "Make the bucket public"
    answer: "Attach an IAM role to the instance or workload"
    explanation: >-
      An instance profile, or workload identity on Kubernetes (IRSA, GKE Workload Identity), gives
      the process temporary, automatically rotated credentials. Static keys get copied, leaked and
      never rotated.
  - prompt: AWS security groups and network ACLs differ in one key way. Which is it?
    kind: mcq
    options:
      - "Security groups are stateful; network ACLs are stateless"
      - "Security groups apply to subnets; NACLs apply to instances"
      - "NACLs can only allow traffic, never deny it"
      - "Security groups only work for IPv6"
    answer: "Security groups are stateful; network ACLs are stateless"
    explanation: >-
      A security group automatically allows the return traffic of an allowed connection. A NACL
      evaluates each direction separately, so you must also allow the ephemeral return ports.
      Security groups attach to network interfaces; NACLs attach to subnets and can contain deny
      rules.
  - prompt: Your service in a VPC calls S3 heavily through a NAT gateway and the bill is high. What usually fixes it?
    kind: mcq
    options:
      - "A gateway VPC endpoint for S3"
      - "A bigger NAT gateway"
      - "Moving the instances to a public subnet"
      - "Compressing objects before upload"
    answer: "A gateway VPC endpoint for S3"
    explanation: >-
      A gateway endpoint routes S3 (and DynamoDB) traffic inside AWS's network with no data
      processing charge, bypassing the NAT gateway. It also lets bucket policies require requests to
      come through your endpoint.
---

The network and permission questions behind most cloud incidents.
