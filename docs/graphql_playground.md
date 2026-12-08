# GraphQL Playground

## Running Locally

You can visit `http://localhost:8085/api/graph/playground` to access a GraphQL playground while the Go backend is running. You will need to enter `/api/graph/query` as the query path in the UI for this to work.

### Authorization

The GraphQL endpoints require a valid `Authorization` header to use, which can be set in the "HTTP Headers" section in the lower-left of the playground. The value for this header is `"Local <JSON string>"` with quotes in the JSON string escaped. Include a local user ID, like so:

```
{ "Authorization":"Local {\"euaId\":\"ABCD\",\"favorLocalAuth\":true}"}
```

#### Job Codes

Job codes can be included in an array for querying endpoints such as `systemIntake` that require them:

```
{ "Authorization":"Local {\"euaId\":\"ABCD\", \"favorLocalAuth\":true, \"jobCodes\":[\"MINT_USER_NONPROD\"]}"}
```
Additional job codes beyond/instead of `MINT_USER_NONPROD` can be included in the `jobCodes` array, just make sure to escape the `"`'s around the job code names.

#### EUA ID

Use the `euaId` field to select a local user. Some operations also require additional job codes:

```
{ "Authorization":"Local {\"euaId\":\"ABCD\",\"favorLocalAuth\":true, \"jobCodes\":[\"MINT_USER_NONPROD\", \"MINT_ASSESSMENT_NONPROD\"]}"}
```


## Running in Deployed Environments

The GraphQL playground can also be used in the deployed dev/impl/prod environments. Access it with the same `/api/graph/playground` path, with the appropriate domain, i.e. `https://dev.<TODO>.cms.gov/api/graph/playground`. You'll still need to enter `/api/graph/query` in the playground UI. To authenticate, you'll need to log in to the environment, then get the Bearer token returned by Okta. The easiest way to do this is by opening the browser dev tools, then running the following command:

```
`{"Authorization":"Bearer ${JSON.parse(localStorage.getItem('okta-token-storage')).accessToken.accessToken}"}`
```

This will return a string with the authorization header you need, containing a Bearer token in the form of a long base64-encoded string:

![Browser dev tools console, showing the result of the above command](./images/graphql_playground/browser_console.png)


Copy the string (_without_ the surrounding quotes). In the GraphQL playground, paste the string in the HTTP Headers section to authenticate your requests.

![GraphQL Playground, HTTP Headers section, showing the Authorization header with the token added](./images/graphql_playground/graphql_playground_header.png)

## Exporting operational solution help

From the repository root, with frontend dependencies installed, run:

```sh
scripts/dev export:solution_help
```

This uses `http://localhost:8085/api/graph/query`, local authorization with the mock user `ABCD`, and writes `solution-help.csv` in the repository root, replacing it if it already exists. Local authorization must be enabled in the backend. Set `MINT_GRAPHQL_AUTH` to override the default authorization header.

For a deployed environment, pass its HTTPS GraphQL URL and set `MINT_GRAPHQL_AUTH` to a valid `Bearer <token>` authorization header. With an explicit URL, the CSV is written to stdout; redirect it or pass a second argument as the output filename:

```sh
MINT_GRAPHQL_AUTH='Bearer <token>' scripts/dev export:solution_help https://example.com/api/graph/query solution-help.csv
```

Do not commit the token or the export.

The CSV is UTF-8 with a byte order mark so Excel recognizes its encoding. It contains the solution key, name, acronym, GraphQL type, subjects and filter view, and English help content. Help is split into description, capabilities, other about sections, timeline description and timeline steps. About sections with "capability" or "capabilities" in their headings go in `help_capabilities`; other sections go in `help_about_sections`. Remaining help fields are preserved by section in `help_other`.

The export includes solutions found in either source; when GraphQL has no entry, the name comes from the frontend and GraphQL fields are empty. Shared help sections use the referenced solution's content. Arrays and structured help are JSON inside CSV cells; translation markup and links are preserved. References to `window.location.origin` remain literal. Component-specific hardcoded content and links are not rendered. The query does not request contacts, contractors, owners, or model usage, although help text itself may mention contacts.
