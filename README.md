`hermes` is a command line tool that decrypts licensed `.ipa` app packages using FairPlay state provisioned for the Apple Account that acquired them. This is for educational research only and it does not grant you access to apps you do not have a liecnse for.

## Requirements

* macOS, Linux or Window.
* An Apple Account that owns the app.

## Usage

To get started, run the following command.

    $ hermes --help
    Usage: hermes [flags] [ipa path]
           hermes auth login [--interface name]
    Decrypt a licensed IPA with your Apple account.
      -i string
            shorthand for --interface (default "en0")
      -interface string
            built-in Mac network interface (default "en0")
      -o string
            shorthand for --output
      -output string
            optional output IPA path; defaults beside the input with a -decrypted suffix

Authenticate and cache FairPlay state before decrypting an app:

    $ hermes auth login --interface eth0

Choose a network interface with a six-byte hardware address. Use the same interface and operating system user for later decryption. Hermes prompts for the Apple Account email and password, then asks for a verification code only if Apple requires one. This command does not require an IPA, and it does not use ipatool's login. Cached FairPlay state is private to this user and machine.

Decrypt an app package owned by that account:

    $ hermes --interface eth0 App.ipa

If the cached state does not cover an app, Hermes prompts again while decrypting it. Use the Apple Account that acquired the app.

## Compiling

The tool can be compiled using the Go toolchain.

    $ make generate
    $ go build -o hermes .

Profile generation retrieves the runtime assets needed for authentication. The generated files are excluded from Git.

Unit tests can be executed with the following command.

    $ make test

Run the complete formatting, lint, test, platform, and build checks before submitting changes.

    $ make check

## License

`hermes` is released under the [MIT license](https://github.com/majd/hermes/blob/main/LICENSE).
