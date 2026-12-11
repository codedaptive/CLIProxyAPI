# Temporary GPT-6.3 Astra catalog support

The fork supports `gpt-6.3-astra` while the upstream model catalogs catch up.
The Codex client entry was captured from OpenAI's Codex model endpoint on
December 11, 2026 and was identical for both locally enabled paid accounts.
The general registry entry makes the model routable through Codex OAuth on
Plus, Pro, and Team tiers. This does not alias requests to an older model.

Supported effort values are `low`, `medium`, `high`, `xhigh`, `max`, `ultra`,
and `persistent`. Native Responses requests can use `reasoning.effort`;
the proxy also accepts model suffixes such as `gpt-6.3-astra(high)`.

The registry bridge restores only Astra 6.3 when an incoming general/client
catalog still contains Astra 6.2 but lacks Astra 6.3. It applies to local-file
and remote refreshes. A supplied Astra 6.3 definition always takes precedence.
Restricted catalogs without Astra 6.2 are not expanded, free-tier entries are
not added, and per-credential OAuth model exclusions continue to apply.

The default context window is 272,000 tokens; the live Codex client metadata
advertises an extended maximum of 872,000. The general catalog retains the
previous Astra entry's 128,000 output limit; the live endpoint does not publish
a separate output limit. This patch does not add pricing estimates.

Once upstream publishes Astra 6.3 in both catalogs, remove
`internal/registry/astra63_compat.go`, its two general-catalog loader calls,
the client-loader augmentation, and the bridge tests. Keep the model entries
and model-specific effort handling unless upstream supplies replacements.

Related upstream tracking:

- https://github.com/router-for-me/CLIProxyAPI/pull/9011
- https://github.com/router-for-me/CLIProxyAPI/pull/9013
- https://github.com/router-for-me/CLIProxyAPI/issues/9014
