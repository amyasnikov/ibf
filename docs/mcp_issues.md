1. Terraform plugin-cache configuration was the biggest runtime problem. Schema synchronization tried to create /tmp/ibf as a directory even though it was the InfraBuffet executable. Setting TF_PLUGIN_CACHE_DIR fixed it, but this requirement was not documented in the MCP guides.
      Add startup validation and document the setting.

   2. Provider-type updates silently ignored immutable fields. I submitted name and link in providertypes.update; the API returned success but changed only version. Unsupported fields should be rejected with a clear 422, not silently ignored. This forced me to delete and recreate
      the provider type.

   3. teams.list_members is broken through MCP. It failed with Invalid input: expected record, received array. The endpoint’s array response needs to be wrapped or the MCP structured-output schema corrected.

   4. ibf_describe is too shallow for complex objects. form_fields is documented only as an array of arbitrary objects. The supported field types, modes, block_accessor, provider injection, nested array schemas, and validator structure had to be discovered from the UI JavaScript.
      These schemas and examples should be exposed directly.

   5. The JavaScript validator contract needs proper documentation and a test operation. I had to install a diagnostic validator to discover:
       • the shape of block
       • that inputs are under block.values
       • the contents of context
       • the null versus error-string return convention
         A documented validate-only operation accepting template ID and values would avoid creating and deleting temporary blocks.

   6. Validator context is insufficient for cross-template validation. It did not expose the selected pool’s values, so I could not reliably enforce TCP/HTTP VIP-to-pool protocol compatibility. Provide referenced-block values or document a supported read-only lookup mechanism.

   7. Search needs better tokenization and synonyms. Natural searches such as block templates list, scopes list create, and datasources often returned nothing, while exact identifiers such as blocktemplates or scopes worked. Search should reliably match operation IDs, entity names,
      actions, and singular/plural forms.

   8. Schema-sync behavior is misleading. The provisioning guide says to schedule synchronization manually, but creating and updating provider types already scheduled jobs. Following the guide produced duplicate jobs. Document automatic scheduling and make manual synchronization
      idempotent while a job is already active.

   9. Naming rules are inconsistent and discovered only through errors. Data sources, block templates, and scopes accept different character sets. In particular, health-check was rejected as a template name while hyphens were accepted elsewhere. Document these rules centrally and
      consider separate machine identifiers and display names.

   10. Some validation constraints appear inconsistent between UI and API. The API required dedup_length < 5, while the UI input allowed a maximum of 5. These should use the same boundary and error description.

   11. MCP connection errors during restart were unhelpful. fetch failed and Not connected do not distinguish a restarting server from an authentication or configuration problem. A clearer health error and automatic session recovery would improve operational use.

   12. The initial setup needs a reliable preflight check. A single MCP/runtime diagnostic covering executable existence, plugin-cache writability, database connectivity, and worker availability would have caught the actual blockers before objects and failed jobs were created.
   