import pulumi
import pulumi_kividb as kividb

# An Essentials database on AWS. The API key comes from KIVIDB_API_KEY, or
# `pulumi config set --secret kividb:apiKey <key>`.
cache = kividb.Instance(
    "cache",
    name="orders-cache",
    tier="essentials",
    cloud="aws",
    region="us-east-1",
    data_size_gb=8,
)

pulumi.export("endpoint", cache.endpoint)
