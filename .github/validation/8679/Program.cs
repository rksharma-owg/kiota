using Discovery;
using Microsoft.Kiota.Abstractions.Authentication;
using Microsoft.Kiota.Http.HttpClientLibrary;

using var adapter = new HttpClientRequestAdapter(new AnonymousAuthenticationProvider());
adapter.BaseUrl = "https://example.invalid";
var client = new ApiClient(adapter);
var builder = client.Api.V2.Path1.Path2[Guid.Empty].Files["Standard"]["AnyFile.txt"];
var info = builder.ToGetRequestInformation(c => {
    c.QueryParameters.LockId = Guid.Parse("ffffffff-ffff-ffff-ffff-ffffffffffff");
    c.QueryParameters.Revision = 123;
});
info.PathParameters["baseurl"] = "https://example.invalid";
Console.WriteLine("Template=" + info.UrlTemplate);
Console.WriteLine("QueryBagCount=" + info.QueryParameters.Count);
Console.WriteLine("URI=" + info.URI);
var query = System.Web.HttpUtility.ParseQueryString(info.URI.Query);
Console.WriteLine("ExpandedQueryCount=" + query.Count);
return query.Count == 2 && query["lockId"] != null && query["revision"] == "123" ? 0 : 1;
