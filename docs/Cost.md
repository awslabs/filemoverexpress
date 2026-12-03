# Cost

File Mover Express is free and open source (Apache-2.0). The only charges are for
the AWS resources it moves data into and out of - primarily Amazon S3, and
optionally Amazon EC2 if you choose to run the daemon on an EC2 instance.

> The figures below are estimates for planning only. They use public on-demand
> list prices in one region and exclude taxes and any negotiated pricing. Confirm
> current rates on the [Amazon S3 pricing](https://aws.amazon.com/s3/pricing/),
> [Amazon EC2 pricing](https://aws.amazon.com/ec2/pricing/), and
> [data transfer pricing](https://aws.amazon.com/ec2/pricing/on-demand/#Data_Transfer) pages, or model your
> own workload with the [AWS Pricing Calculator](https://calculator.aws/).

## Assumptions

- Region: US East (N. Virginia), `us-east-1`
- 10 TB of media uploaded and kept in S3 Standard per month
- About 100,000 upload (PUT / multipart) requests per month
- 1 TB downloaded back to on-premises per month
- Daemon runs on a workstation or server you already own (no EC2 charge). An
  optional EC2-hosted daemon is shown separately.

## Sample monthly cost

| Component | Basis | Estimated monthly |
|---|---|---|
| S3 Standard storage | 10 TB x ~$0.023 per GB-month | ~$235 |
| S3 request charges | ~100k PUT x $0.005 per 1,000; GET negligible | ~$1 |
| Data transfer in (uploads) | Inbound to Amazon S3 is free | $0 |
| Data transfer out (1 TB downloads) | ~$0.09 per GB after the first 100 GB free | ~$83 |
| **Subtotal (self-hosted daemon)** | | **~$319 / month** |

### Optional: EC2-hosted daemon

If you run the daemon on an Amazon EC2 instance instead of a machine you already
own:

| Component | Basis | Estimated monthly |
|---|---|---|
| EC2 instance (for example `m5.large`) | ~$0.096 per hour | ~$70 if left running; stop it when idle to pay only for the hours used |

## Keeping cost down

- Match the S3 storage class to your retention pattern: S3 Standard for active
  media, and S3 Glacier Instant Retrieval, Flexible Retrieval, or Deep Archive
  for archival. Storage, retrieval, and request pricing differ by class.
- S3 Glacier classes have a minimum storage duration (for example 90 days for
  Flexible Retrieval, 180 days for Deep Archive); deleting or overwriting an
  object earlier still bills the remaining days as an early-delete charge, so
  avoid Glacier classes for short-lived media.
- Use an [S3 Lifecycle](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html)
  rule to transition or expire old objects automatically.
- Inbound transfer to Amazon S3 is free; most of the cost is storage, plus egress
  when you pull media back out.
- Stop or terminate an EC2-hosted daemon when it is not in use.
