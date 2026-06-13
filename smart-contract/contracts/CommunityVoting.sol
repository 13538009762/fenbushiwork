// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract CommunityVoting {
    address public admin;

    struct Proposal {
        uint256 id;
        string title;
        string description;
        uint256 deadlineBlock;
        uint256 yesVotes;
        uint256 noVotes;
        bool exists;
    }

    mapping(address => bool) public voters;
    mapping(uint256 => Proposal) public proposals;
    mapping(uint256 => mapping(address => bool)) public hasVoted;

    uint256 public proposalCount;

    event VoterAdded(address indexed voter);
    event VoterRemoved(address indexed voter);
    event ProposalCreated(uint256 indexed id, string title, uint256 deadlineBlock);
    event Voted(uint256 indexed proposalId, address indexed voter, bool support);

    modifier onlyAdmin() {
        require(msg.sender == admin, "Only admin can perform this action");
        _;
    }

    modifier onlyVoter() {
        require(voters[msg.sender], "Not a whitelisted voter");
        _;
    }

    modifier proposalExists(uint256 _proposalId) {
        require(proposals[_proposalId].exists, "Proposal does not exist");
        _;
    }

    constructor() {
        admin = msg.sender;
    }

    function addVoter(address _voter) external onlyAdmin {
        require(!voters[_voter], "Voter already whitelisted");
        voters[_voter] = true;
        emit VoterAdded(_voter);
    }

    function removeVoter(address _voter) external onlyAdmin {
        require(voters[_voter], "Address is not a whitelisted voter");
        voters[_voter] = false;
        emit VoterRemoved(_voter);
    }

    function createProposal(string memory _title, string memory _description, uint256 _blockDuration) external onlyAdmin {
        require(_blockDuration > 0, "Duration must be greater than 0");

        proposalCount++;
        uint256 deadlineBlock = block.number + _blockDuration;

        proposals[proposalCount] = Proposal({
            id: proposalCount,
            title: _title,
            description: _description,
            deadlineBlock: deadlineBlock,
            yesVotes: 0,
            noVotes: 0,
            exists: true
        });

        emit ProposalCreated(proposalCount, _title, deadlineBlock);
    }

    function vote(uint256 _proposalId, bool _support) external onlyVoter proposalExists(_proposalId) {
        Proposal storage proposal = proposals[_proposalId];
        
        require(block.number <= proposal.deadlineBlock, "Voting period has ended");
        require(!hasVoted[_proposalId][msg.sender], "You have already voted on this proposal");

        hasVoted[_proposalId][msg.sender] = true;

        if (_support) {
            proposal.yesVotes++;
        } else {
            proposal.noVotes++;
        }

        emit Voted(_proposalId, msg.sender, _support);
    }

    function getProposalDetails(uint256 _proposalId) external view proposalExists(_proposalId) returns (
        uint256 id,
        string memory title,
        string memory description,
        uint256 deadlineBlock,
        uint256 yesVotes,
        uint256 noVotes,
        bool isClosed
    ) {
        Proposal storage proposal = proposals[_proposalId];
        isClosed = block.number > proposal.deadlineBlock;
        return (
            proposal.id,
            proposal.title,
            proposal.description,
            proposal.deadlineBlock,
            proposal.yesVotes,
            proposal.noVotes,
            isClosed
        );
    }
}
