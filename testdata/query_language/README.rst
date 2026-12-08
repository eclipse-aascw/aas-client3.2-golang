Queries from the Specification
==============================

The queries in this directory are copied from `admin-shell-io/aas-specs-api`_ at
the tag ``v3.2.0`` (commit ``f136ba1``), licensed under CC BY 4.0 like the OpenAPI
in ``../openapi``. The unit tests in ``dev/tests/test_query_language.py`` check
that each validates against the schema ``Query`` of the pinned OpenAPI, and that
the client sends it unchanged after aas-core3.2 parsed it.

* ``query_language_*.json`` are the examples of the queries in
  ``documentation/IDTA-01002-3/modules/ROOT/pages/query-language.adoc``.
  In ``query_language_and_of_matches.json`` and ``query_language_or_of_matches.json``
  we removed the line breaks with the indentation in the middle of the field
  identifiers (such as ``"$aas#assetInformation.\n  specificAssetIds[].name"``),
  which come from the layout of the document; the schema rightly rejects them.
* ``test_query_json_schema_test1.json`` is
  ``documentation/IDTA-01002-3/modules/ROOT/pages/http-rest-api/test/query/test1.json``.
* ``test_complex_query_payload.json`` and ``test_field_to_field_comparison.json``
  are the queries of ``test_complex_query_payload_is_valid`` and
  ``test_field_to_field_comparison_is_valid`` in ``test_query_json_schema.py`` of
  the same directory.

The directory is not re-recorded by ``dev/dev_scripts/rerecord_tests.py``.

.. _admin-shell-io/aas-specs-api: https://github.com/admin-shell-io/aas-specs-api
