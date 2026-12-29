class Cpat < Formula
  desc "Copy file and directory paths to the clipboard"
  homepage "https://github.com/ynlmz/cpat"
  license "MIT"
  head "https://github.com/ynlmz/cpat.git", branch: "main"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args, "."
    generate_completions_from_executable(bin/"cpat", "completion")
  end

  test do
    (testpath/"my file").write "example"
    assert_equal "my file", shell_output("#{bin}/cpat --stdout --raw -r --no-newline 'my file'")
  end
end
