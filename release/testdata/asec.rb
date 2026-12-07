cask "asec" do
  arch arm: "arm64", intel: "amd64"

  version "0.1.0"
  sha256 arm:   "2222222222222222222222222222222222222222222222222222222222222222",
         intel: "1111111111111111111111111111111111111111111111111111111111111111"

  url "https://github.com/davidklassen/asec/releases/download/v#{version}/asec-darwin-#{arch}.tar.gz"
  name "asec"
  desc "Secrets for local development"
  homepage "https://github.com/davidklassen/asec"

  depends_on macos: :ventura

  binary "asec"
end
