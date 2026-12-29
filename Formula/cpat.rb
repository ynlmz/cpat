class Cpat < Formula
  desc "Copy file and directory paths to the clipboard"
  homepage "https://github.com/ynlmz/cpat"
  version "0.2.0"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_darwin_arm64.tar.gz"
      sha256 "a7e44bda6ca65441de074780fd194124786001222816c133b0ba9ec60eab745f"
    end

    on_intel do
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_darwin_amd64.tar.gz"
      sha256 "69313fe02f2016db7421ef9b1c01953eb33d8a147d9a931aed53d152037e73d0"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_linux_arm64.tar.gz"
      sha256 "1d0cf1322c1943f001287c9feb0919969f6ccf5469e26a20c7660c5643718d3b"
    end

    on_intel do
      url "https://github.com/ynlmz/cpat/releases/download/v#{version}/cpat_#{version}_linux_amd64.tar.gz"
      sha256 "1174d5aa46d015a8d17dcf6d231582d8e007b6202b42060ab890109ba295c38f"
    end
  end

  def install
    bin.install "cpat"
    bash_completion.install "completions/cpat.bash" => "cpat"
    zsh_completion.install "completions/cpat.zsh" => "_cpat"
    fish_completion.install "completions/cpat.fish"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/cpat --version")
    (testpath/"my file").write "example"
    assert_equal "my file", shell_output("#{bin}/cpat --stdout --raw -r --no-newline 'my file'")
  end
end
