class Disks < Formula
  desc "Drive health from SMART on one screen"
  homepage "https://github.com/eyecrasher0/disks"
  url "https://github.com/eyecrasher0/disks/releases/download/v1.0.0/disks-1.0.0.tar.gz"
  sha256 "385335337eaa1fd731a6d3a206fecaeb101199427aae7f7463cc63cba085d757"
  license "GPL-3.0-only"

  depends_on "go" => :build
  depends_on "smartmontools"

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version}")
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/disks --version")
  end
end
