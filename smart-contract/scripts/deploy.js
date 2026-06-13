const hre = require("hardhat");

async function main() {
  const [deployer] = await hre.ethers.getSigners();
  console.log("Deploying contracts with the account:", deployer.address);

  const CommunityVoting = await hre.ethers.getContractFactory("CommunityVoting");
  const communityVoting = await CommunityVoting.deploy();

  await communityVoting.waitForDeployment();

  const address = await communityVoting.getAddress();
  console.log("CommunityVoting deployed to:", address);
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
