# SPDX-FileCopyrightText: 2026 aas-client3.2-python AUTHORS
#
# SPDX-License-Identifier: MIT

"""
Execute the operations which the Submodel Repository delegates during the live tests.

BaSyx Go does not execute an ``Operation`` itself. It sends the input and
the in-output arguments as a JSON array of operation variables in a POST to
the URL given by the qualifier ``invocationDelegation`` of the operation, and
takes the response as the result (see ``docker-compose.yml`` for why this service
runs next to the repository).

The paths give the behavior, so that every test picks the one it needs:

* ``/echo`` gives every argument back as an output argument, with the suffix
  ``Out`` added to its ID-short (``count`` becomes ``countOut``), since
  the ID-shorts of the input and the output variables of an operation must be
  unique (AASd-134),
* ``/slow`` does the same, but only after :py:data:`SLOW_SECONDS`, so that
  the asynchronous invocations can be observed while they are running,
* ``/failed`` gives an operation result with the execution state ``Failed``, and
* ``/broken`` responds with the status 500, as a crashing service would.

This script is not part of the client. It uses only the standard library, so that
it runs in a plain Python image without any installation.
"""

import copy
import http.server
import json
import time
from typing import Any, Final, List, Tuple

#: Where to listen; only the repository in the same network namespace reaches it
ADDRESS: Final[Tuple[str, int]] = ("127.0.0.1", 8081)

#: How long ``/slow`` takes
SLOW_SECONDS: Final[float] = 2.0


def _echo(arguments: List[Any]) -> List[Any]:
    """Give the operation variables back with the suffix ``Out`` in their ID-shorts."""
    echoed = copy.deepcopy(arguments)
    for variable in echoed:
        variable["value"]["idShort"] += "Out"
    return echoed


class _Handler(http.server.BaseHTTPRequestHandler):
    def _respond(self, status: int, payload: Any) -> None:
        body = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self) -> None:
        length = int(self.headers.get("Content-Length", "0"))
        arguments = json.loads(self.rfile.read(length) or b"[]")

        if self.path == "/echo":
            self._respond(200, {"outputArguments": _echo(arguments)})
        elif self.path == "/slow":
            time.sleep(SLOW_SECONDS)
            self._respond(200, {"outputArguments": _echo(arguments)})
        elif self.path == "/failed":
            self._respond(
                200,
                {
                    "executionState": "Failed",
                    "success": False,
                    "messages": [
                        {"messageType": "Error", "text": "The operation failed."}
                    ],
                },
            )
        elif self.path == "/broken":
            self._respond(500, {"messages": [{"text": "The service crashed."}]})
        else:
            self._respond(404, {"messages": [{"text": f"Unknown path {self.path}"}]})


def main() -> None:
    """Serve until the container is stopped."""
    server = http.server.ThreadingHTTPServer(ADDRESS, _Handler)
    server.serve_forever()


if __name__ == "__main__":
    main()
