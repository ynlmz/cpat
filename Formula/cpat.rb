# NOTE: SHA256 hashes must be updated after first release.
# After running `git tag v0.1.0 && git push --tags`:
#   1. goreleaser creates releases and dist/checksums.txt
#   2. Update SHA256 values below from checksums.txt
#   3. Run: brew fetch Formula/cpat.rb (to verify)
class Cpat < Formula
  desc "Copy file paths to clipboard from the terminal"
  homepage "https://github.com/ynlmz/cpat"
  version "0.1.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_darwin_arm64.tar.gz"
      sha256 "PLACEHOLDER_DARWIN_ARM64_SHA256"
    else
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_darwin_amd64.tar.gz"
      sha256 "PLACEHOLDER_DARWIN_AMD64_SHA256"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_linux_arm64.tar.gz"
      sha256 "PLACEHOLDER_LINUX_ARM64_SHA256"
    else
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_linux_amd64.tar.gz"
      sha256 "PLACEHOLDER_LINUX_AMD64_SHA256"
    end
  end

  def install
    bin.install "cpat"
    bash_completion.install "completions/cpat.bash" => "cpat"
    zsh_completion.install "completions/cpat.zsh" => "_cpat"
    fish_completion.install "completions/cpat.fish"
  end

  test do
    # Binary executes and returns version string.
    # Clipboard is not available in brew test sandbox.
    assert_match version.to_s, shell_output("#{bin}/cpat --version")
  end
end
