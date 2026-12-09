OpenAPI from the Specification
==============================

The OpenAPI documents in this directory are copied unchanged from
`admin-shell-io/aas-specs-api`_ at ``v3.2.0`` (commit ``f136ba1``), licensed under
CC BY 4.0:

* ``Entire-API-Collection-V3.2.yaml`` is ``Entire-API-Collection/V3.2.yaml``,
* ``Part2-API-Schemas-openapi.yaml`` is ``Part2-API-Schemas/openapi.yaml``, and
* ``profiles/<ServiceSpecification>/V3.2_SSP-<number>.yaml`` are the normative
  documents of the profiles, ``<ServiceSpecification>/V3.2_SSP-<number>.yaml``.

Do not edit them by hand. To update them, copy the files from a new tag of
``admin-shell-io/aas-specs-api`` with the names above, then write their JSON
copies (``*.json`` next to each ``*.yaml``), which the checks read::

    python3 _dev_scripts/openapi_to_json.py

The ``openapi`` job of ``.github/workflows/ci.yml`` checks that the JSON copies
are up to date.

.. _admin-shell-io/aas-specs-api: https://github.com/admin-shell-io/aas-specs-api
