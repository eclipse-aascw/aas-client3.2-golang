Profiles from the Specification
===============================

The OpenAPI documents in this directory are copied unchanged from
`admin-shell-io/aas-specs-api`_ together with the OpenAPI in ``..``; see
``../README.rst`` for the version. Each one is
``<ServiceSpecification>/V3.2_SSP-<number>.yaml`` of the repository, the normative
definition of a service specification profile.

The unit tests in ``dev/tests/test_profiles.py`` check that
``aas_client3_2.profiles`` lists exactly these profiles, each with the functions which
implement its operations. The operations are matched with those of
``../Entire-API-Collection-V3.2.yaml`` by their methods and paths, since the profiles
re-use some operation IDs for different paths.

.. _admin-shell-io/aas-specs-api: https://github.com/admin-shell-io/aas-specs-api
