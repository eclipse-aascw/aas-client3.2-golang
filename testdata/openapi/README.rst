OpenAPI from the Specification
==============================

The OpenAPI documents in this directory are copied unchanged from
`admin-shell-io/aas-specs-api`_ at ``v3.2.0`` (commit ``f136ba1``), licensed under
CC BY 4.0:

* ``Entire-API-Collection-V3.2.yaml`` is ``Entire-API-Collection/V3.2.yaml``,
* ``Part2-API-Schemas-openapi.yaml`` is ``Part2-API-Schemas/openapi.yaml``, and
* ``profiles/<ServiceSpecification>/V3.2_SSP-<number>.yaml`` are the normative
  documents of the profiles, ``<ServiceSpecification>/V3.2_SSP-<number>.yaml``.

Do not edit them by hand. Update them with::

    python dev/dev_scripts/update_openapi.py

The workflow ``.github/workflows/check-openapi.yml`` runs the tests which depend on
them whenever they change.

.. _admin-shell-io/aas-specs-api: https://github.com/admin-shell-io/aas-specs-api
