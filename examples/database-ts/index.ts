import * as kividb from "@kividbio/pulumi";

// An Essentials database on AWS. The API key comes from KIVIDB_API_KEY, or
// `pulumi config set --secret kividb:apiKey <key>`.
const cache = new kividb.Instance("cache", {
    name: "orders-cache",
    tier: "essentials",
    cloud: "aws",
    region: "us-east-1",
    dataSizeGb: 8,
});

export const endpoint = cache.endpoint;
