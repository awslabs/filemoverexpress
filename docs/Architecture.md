# Architecture

This page is the architecture overview for Guidance for High-Throughput Media
File Transfer on AWS. It shows how File Mover Express moves large media files
between on-premises production storage and Amazon S3 at high throughput, with
optional integrity verification, automated hot-folder ingest, and storage-class
selection at upload. Operators track transfer status, failures, and throughput in
the File Mover Express Jobs view and its exported transfer reports.

## Architecture diagram

![Reference architecture for high-throughput media file transfer: media sources and a hot folder on the customer production site feed the File Mover Express daemon, which authenticates with AWS IAM or OIDC federation through AWS STS and transfers files over HTTPS to an Amazon S3 bucket with selectable storage classes; an optional daemon runs on Amazon EC2.](screenshots/architecture.png)

## How it works

1. Media files arrive from cameras, scanners, instruments, or render exports,
   either on direct-attached drives such as USB-C drives and card readers, or on
   optional shared network-attached storage (NAS).
2. Optionally, the File Mover Express (FME) daemon watches a hot folder and
   queues new files automatically. A headless remote daemon on an on-premises
   server or edge node can transfer files from shared storage for a whole
   facility.
3. The daemon can verify file integrity with XXH3, xxHash, or MD5 checksums and
   Media Hash List (MHL) files, confirming that each transferred copy matches its
   source.
4. Operators control the FME daemon wherever it runs, on a workstation, an
   on-premises server, or Amazon Elastic Compute Cloud (Amazon EC2). They use the
   desktop app, the command line interface (CLI), or an AI agent through the
   built-in Model Context Protocol (MCP) server.
5. The daemon authenticates with AWS Identity and Access Management (IAM) named
   profiles, or uses OpenID Connect (OIDC) federation with a corporate identity
   provider to obtain temporary credentials from AWS Security Token Service
   (AWS STS).
6. The daemon uploads files to an Amazon Simple Storage Service (Amazon S3)
   bucket over HTTPS with Transport Layer Security (TLS). Parallel multipart
   uploads scale with available CPU cores and bandwidth, and transfers pause and
   resume at file boundaries.
7. Amazon S3 writes each object directly to the storage class selected in the
   transfer profile, including S3 Intelligent-Tiering and the S3 Glacier storage
   classes, and encrypts new objects at rest by default.
8. The daemon downloads assets from Amazon S3 with parallel multipart downloads.
   Restore objects in S3 Glacier Flexible Retrieval or S3 Glacier Deep Archive
   before download. Optionally, run the daemon on Amazon EC2 for transfers within
   AWS.

## AWS services in this Guidance

| AWS service | Category | Role in the architecture |
|---|---|---|
| [Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/Welcome.html) | Core | Destination object store for transferred media. The transfer profile selects the storage class at upload (S3 Standard, S3 Intelligent-Tiering, or an S3 Glacier class), and new objects are encrypted at rest by default. |
| [AWS Identity and Access Management (IAM)](https://docs.aws.amazon.com/IAM/latest/UserGuide/introduction.html) | Core | Authorizes the daemon's access to the S3 bucket through a named profile or role scoped with least-privilege permissions. |
| [AWS Security Token Service (AWS STS)](https://docs.aws.amazon.com/STS/latest/APIReference/welcome.html) | Supporting | Issues the temporary credentials the daemon uses when authenticating through OIDC federation with a corporate identity provider, instead of long-lived access keys. |
| [Amazon EC2](https://docs.aws.amazon.com/ec2/) | Optional | Hosts the FME daemon when you run it inside AWS, for example a shared facility daemon or cloud-to-cloud transfers. The daemon runs equally on a workstation or an on-premises server, so EC2 is not required. |

## Next steps

- [Getting Started](Getting-Started) for your first transfer
- [Configuration](Configuration) to set up a transfer profile and storage class
- [Security](Security) for the required IAM permissions
- [Cost](Cost) for an estimate and a sample cost table
