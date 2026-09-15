# config-none

This directory exists only to keep an otherwise empty fixture in git: git does
not track empty directories, and this fixture's whole point is that there is no
`.efx-next.yaml` here at all. `TestConfigLoad`'s `absent` case loads this
directory and asserts the loader reports an absence rather than a problem.

Do not add a configuration file here — the fixture's name is its assertion.
