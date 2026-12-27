# Contributing

Pull requests are welcome to solve bugs, add new features and also to help me with the open issues that can be found here ![GitHub issues](https://img.shields.io/github/issues/pouriyajamshidi/tcping.svg).

1. Pick any issue that you feel comfortable with.
2. Fork the repository.
3. Create a branch.
4. Commit your work.
5. Add tests if possible.
6. Run `make check`. It checks formatting, vets, lints and tests, which is what the pull request runs too. If it flags formatting or outdated constructs, `make format` and `make fix` apply them.
7. If you changed the dependencies, run `make nix-update` so the flake keeps building, and commit the change. Without Nix installed, `make nix-update CONTAINER=1` does the same thing in a container.
8. Create a pull request

Please make sure to only work on a specific issue on your pull request and not address two or more tickets in one PR. This will help me to review your pull request easier and also contributes to a cleaner git history.

Unless you are fixing a tiny issue, please open an issue first to discuss it before starting work.

## Simulating a bad network

To test your changes against latency, packet loss, or a blocked host, `tools/netcond.sh` can add those conditions and clear them afterwards:

```bash
sudo ./tools/netcond.sh delay 1.1.1.1 800ms 200ms 30
sudo ./tools/netcond.sh loss 1.1.1.1 40
sudo ./tools/netcond.sh clear
```
