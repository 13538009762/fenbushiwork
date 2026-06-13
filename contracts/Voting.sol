// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract Voting {
    address public admin;

    struct Proposal {
        uint256 id;
        string title;
        string description;
        uint256 deadlineTimestamp;
        uint256 yesVotes;
        uint256 noVotes;
        bool isClosed;
    }

    mapping(address => bool) public votersWhitelist;
    mapping(uint256 => Proposal) public proposals;
    mapping(uint256 => mapping(address => bool)) public hasVoted;

    uint256 public proposalCount;

    event VoterAdded(address indexed voter);
    event VoterRemoved(address indexed voter);
    event ProposalCreated(uint256 id, string title, uint256 deadlineTimestamp);
    event Voted(uint256 indexed proposalId, address indexed voter, bool support);

    modifier onlyAdmin() {
        require(msg.sender == admin, "Only admin can call this");
        _;
    }

    modifier onlyWhitelisted() {
        require(votersWhitelist[msg.sender], "Not in whitelist");
        _;
    }

    constructor() {
        admin = msg.sender;
    }

    function addVoter(address _voter) external onlyAdmin {
        votersWhitelist[_voter] = true;
        emit VoterAdded(_voter);
    }

    function removeVoter(address _voter) external onlyAdmin {
        votersWhitelist[_voter] = false;
        emit VoterRemoved(_voter);
    }

    function createProposal(string memory _title, string memory _description, uint256 _deadlineTimestamp) external onlyAdmin {
        proposalCount++;
        proposals[proposalCount] = Proposal({
            id: proposalCount,
            title: _title,
            description: _description,
            deadlineTimestamp: _deadlineTimestamp,
            yesVotes: 0,
            noVotes: 0,
            isClosed: false
        });
        emit ProposalCreated(proposalCount, _title, _deadlineTimestamp);
    }

    function vote(uint256 _proposalId, bool _support) external onlyWhitelisted {
        require(_proposalId > 0 && _proposalId <= proposalCount, "Proposal does not exist");
        Proposal storage p = proposals[_proposalId];
        require(!p.isClosed, "Proposal is closed");
        require(block.timestamp <= p.deadlineTimestamp, "Deadline has passed");
        require(!hasVoted[_proposalId][msg.sender], "Already voted on this proposal");

        hasVoted[_proposalId][msg.sender] = true;
        if (_support) {
            p.yesVotes++;
        } else {
            p.noVotes++;
        }

        emit Voted(_proposalId, msg.sender, _support);
    }

    function getProposal(uint256 _proposalId) external view returns (
        uint256 id,
        string memory title,
        string memory description,
        uint256 deadlineTimestamp,
        uint256 yesVotes,
        uint256 noVotes,
        bool isClosed,
        bool isPassed
    ) {
        Proposal storage p = proposals[_proposalId];
        bool closed = p.isClosed || block.timestamp > p.deadlineTimestamp;
        bool passed = false;
        if (p.yesVotes + p.noVotes > 0) {
            passed = p.yesVotes > (p.yesVotes + p.noVotes) / 2;
        }

        return (
            p.id,
            p.title,
            p.description,
            p.deadlineTimestamp,
            p.yesVotes,
            p.noVotes,
            closed,
            passed
        );
    }

    // Admin can manually close if needed
    function closeProposal(uint256 _proposalId) external onlyAdmin {
        require(_proposalId > 0 && _proposalId <= proposalCount, "Proposal does not exist");
        proposals[_proposalId].isClosed = true;
    }
}
