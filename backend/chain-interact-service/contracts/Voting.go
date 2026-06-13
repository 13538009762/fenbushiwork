// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// VotingMetaData contains all meta data concerning the Voting contract.
var VotingMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"title\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"deadlineTimestamp\",\"type\":\"uint256\"}],\"name\":\"ProposalCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"proposalId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"voter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"support\",\"type\":\"bool\"}],\"name\":\"Voted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"voter\",\"type\":\"address\"}],\"name\":\"VoterAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"voter\",\"type\":\"address\"}],\"name\":\"VoterRemoved\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_voter\",\"type\":\"address\"}],\"name\":\"addVoter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"admin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalId\",\"type\":\"uint256\"}],\"name\":\"closeProposal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_title\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_description\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"_deadlineTimestamp\",\"type\":\"uint256\"}],\"name\":\"createProposal\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalId\",\"type\":\"uint256\"}],\"name\":\"getProposal\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"title\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"deadlineTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"yesVotes\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"noVotes\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isClosed\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isPassed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"hasVoted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proposalCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"proposals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"title\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"deadlineTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"yesVotes\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"noVotes\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isClosed\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_voter\",\"type\":\"address\"}],\"name\":\"removeVoter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_proposalId\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_support\",\"type\":\"bool\"}],\"name\":\"vote\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"votersWhitelist\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x608060405234801561001057600080fd5b50336000806101000a81548173ffffffffffffffffffffffffffffffffffffffff021916908373ffffffffffffffffffffffffffffffffffffffff160217905550611ab0806100606000396000f3fe608060405234801561001057600080fd5b50600436106100a95760003560e01c806386c1ff681161007157806386c1ff681461017c578063c7f758a814610198578063c9d27afe146101cf578063da35c664146101eb578063f4ab9adf14610209578063f851a44014610225576100a9565b8063013cf08b146100ae5780630386a016146100e45780630ce0ebf414610100578063438596321461011c5780634567d74c1461014c575b600080fd5b6100c860048036038101906100c39190610e84565b610243565b6040516100db9796959493929190610f6b565b60405180910390f35b6100fe60048036038101906100f99190610e84565b6103a2565b005b61011a6004803603810190610115919061111d565b6104b3565b005b61013660048036038101906101319190611206565b610661565b6040516101439190611246565b60405180910390f35b61016660048036038101906101619190611261565b610690565b6040516101739190611246565b60405180910390f35b61019660048036038101906101919190611261565b6106b0565b005b6101b260048036038101906101ad9190610e84565b6107dc565b6040516101c698979695949392919061128e565b60405180910390f35b6101e960048036038101906101e49190611346565b6109bd565b005b6101f3610ce5565b6040516102009190611386565b60405180910390f35b610223600480360381019061021e9190611261565b610ceb565b005b61022d610e16565b60405161023a91906113b0565b60405180910390f35b600260205280600052604060002060009150905080600001549080600101805461026c906113fa565b80601f0160208091040260200160405190810160405280929190818152602001828054610298906113fa565b80156102e55780601f106102ba576101008083540402835291602001916102e5565b820191906000526020600020905b8154815290600101906020018083116102c857829003601f168201915b5050505050908060020180546102fa906113fa565b80601f0160208091040260200160405190810160405280929190818152602001828054610326906113fa565b80156103735780601f1061034857610100808354040283529160200191610373565b820191906000526020600020905b81548152906001019060200180831161035657829003601f168201915b5050505050908060030154908060040154908060050154908060060160009054906101000a900460ff16905087565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610430576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161042790611477565b60405180910390fd5b60008111801561044257506004548111155b610481576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610478906114e3565b60405180910390fd5b60016002600083815260200190815260200160002060060160006101000a81548160ff02191690831515021790555050565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610541576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161053890611477565b60405180910390fd5b6004600081548092919061055490611532565b91905055506040518060e0016040528060045481526020018481526020018381526020018281526020016000815260200160008152602001600015158152506002600060045481526020019081526020016000206000820151816000015560208201518160010190816105c79190611726565b5060408201518160020190816105dd9190611726565b50606082015181600301556080820151816004015560a0820151816005015560c08201518160060160006101000a81548160ff0219169083151502179055509050507ff5dc0da9afa6d080780a49fd8c680f03d2ddf3c067cd6d0c85360c096644d2d36004548483604051610654939291906117f8565b60405180910390a1505050565b60036020528160005260406000206020528060005260406000206000915091509054906101000a900460ff1681565b60016020528060005260406000206000915054906101000a900460ff1681565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff161461073e576040517f08c379a000000000000000000000000000000000000000000000000000000000815260040161073590611477565b60405180910390fd5b6000600160008373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060006101000a81548160ff0219169083151502179055508073ffffffffffffffffffffffffffffffffffffffff167fa14a79af012d1756818f9bd59ccfc9ad185a71df86b9392d9059d9e6faf6d64460405160405180910390a250565b6000606080600080600080600080600260008b8152602001908152602001600020905060008160060160009054906101000a900460ff16806108215750816003015442115b90506000808360050154846004015461083a9190611836565b1115610869576002836005015484600401546108569190611836565b6108609190611899565b83600401541190505b826000015483600101846002018560030154866004015487600501548787868054610893906113fa565b80601f01602080910402602001604051908101604052809291908181526020018280546108bf906113fa565b801561090c5780601f106108e15761010080835404028352916020019161090c565b820191906000526020600020905b8154815290600101906020018083116108ef57829003601f168201915b5050505050965085805461091f906113fa565b80601f016020809104026020016040519081016040528092919081815260200182805461094b906113fa565b80156109985780601f1061096d57610100808354040283529160200191610998565b820191906000526020600020905b81548152906001019060200180831161097b57829003601f168201915b505050505095509a509a509a509a509a509a509a509a50505050919395975091939597565b600160003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060009054906101000a900460ff16610a49576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610a4090611916565b60405180910390fd5b600082118015610a5b57506004548211155b610a9a576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610a91906114e3565b60405180910390fd5b60006002600084815260200190815260200160002090508060060160009054906101000a900460ff1615610b03576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610afa90611982565b60405180910390fd5b8060030154421115610b4a576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610b41906119ee565b60405180910390fd5b6003600084815260200190815260200160002060003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060009054906101000a900460ff1615610be8576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610bdf90611a5a565b60405180910390fd5b60016003600085815260200190815260200160002060003373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060006101000a81548160ff0219169083151502179055508115610c7657806004016000815480929190610c6c90611532565b9190505550610c91565b806005016000815480929190610c8b90611532565b91905055505b3373ffffffffffffffffffffffffffffffffffffffff16837ff2913dbe661ee2acc4a046d8fbcdc792373bda34c41c6086484b5345e5785e5f84604051610cd89190611246565b60405180910390a3505050565b60045481565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff163373ffffffffffffffffffffffffffffffffffffffff1614610d79576040517f08c379a0000000000000000000000000000000000000000000000000000000008152600401610d7090611477565b60405180910390fd5b60018060008373ffffffffffffffffffffffffffffffffffffffff1673ffffffffffffffffffffffffffffffffffffffff16815260200190815260200160002060006101000a81548160ff0219169083151502179055508073ffffffffffffffffffffffffffffffffffffffff167fa636f4a11e2d3ba7f89d042ecb0a6b886716e98cd49d8fd876ee0f73bced42b860405160405180910390a250565b60008054906101000a900473ffffffffffffffffffffffffffffffffffffffff1681565b6000604051905090565b600080fd5b600080fd5b6000819050919050565b610e6181610e4e565b8114610e6c57600080fd5b50565b600081359050610e7e81610e58565b92915050565b600060208284031215610e9a57610e99610e44565b5b6000610ea884828501610e6f565b91505092915050565b610eba81610e4e565b82525050565b600081519050919050565b600082825260208201905092915050565b60005b83811015610efa578082015181840152602081019050610edf565b60008484015250505050565b6000601f19601f8301169050919050565b6000610f2282610ec0565b610f2c8185610ecb565b9350610f3c818560208601610edc565b610f4581610f06565b840191505092915050565b60008115159050919050565b610f6581610f50565b82525050565b600060e082019050610f80600083018a610eb1565b8181036020830152610f928189610f17565b90508181036040830152610fa68188610f17565b9050610fb56060830187610eb1565b610fc26080830186610eb1565b610fcf60a0830185610eb1565b610fdc60c0830184610f5c565b98975050505050505050565b600080fd5b600080fd5b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b61102a82610f06565b810181811067ffffffffffffffff8211171561104957611048610ff2565b5b80604052505050565b600061105c610e3a565b90506110688282611021565b919050565b600067ffffffffffffffff82111561108857611087610ff2565b5b61109182610f06565b9050602081019050919050565b82818337600083830152505050565b60006110c06110bb8461106d565b611052565b9050828152602081018484840111156110dc576110db610fed565b5b6110e784828561109e565b509392505050565b600082601f83011261110457611103610fe8565b5b81356111148482602086016110ad565b91505092915050565b60008060006060848603121561113657611135610e44565b5b600084013567ffffffffffffffff81111561115457611153610e49565b5b611160868287016110ef565b935050602084013567ffffffffffffffff81111561118157611180610e49565b5b61118d868287016110ef565b925050604061119e86828701610e6f565b9150509250925092565b600073ffffffffffffffffffffffffffffffffffffffff82169050919050565b60006111d3826111a8565b9050919050565b6111e3816111c8565b81146111ee57600080fd5b50565b600081359050611200816111da565b92915050565b6000806040838503121561121d5761121c610e44565b5b600061122b85828601610e6f565b925050602061123c858286016111f1565b9150509250929050565b600060208201905061125b6000830184610f5c565b92915050565b60006020828403121561127757611276610e44565b5b6000611285848285016111f1565b91505092915050565b6000610100820190506112a4600083018b610eb1565b81810360208301526112b6818a610f17565b905081810360408301526112ca8189610f17565b90506112d96060830188610eb1565b6112e66080830187610eb1565b6112f360a0830186610eb1565b61130060c0830185610f5c565b61130d60e0830184610f5c565b9998505050505050505050565b61132381610f50565b811461132e57600080fd5b50565b6000813590506113408161131a565b92915050565b6000806040838503121561135d5761135c610e44565b5b600061136b85828601610e6f565b925050602061137c85828601611331565b9150509250929050565b600060208201905061139b6000830184610eb1565b92915050565b6113aa816111c8565b82525050565b60006020820190506113c560008301846113a1565b92915050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052602260045260246000fd5b6000600282049050600182168061141257607f821691505b602082108103611425576114246113cb565b5b50919050565b7f4f6e6c792061646d696e2063616e2063616c6c20746869730000000000000000600082015250565b6000611461601883610ecb565b915061146c8261142b565b602082019050919050565b6000602082019050818103600083015261149081611454565b9050919050565b7f50726f706f73616c20646f6573206e6f74206578697374000000000000000000600082015250565b60006114cd601783610ecb565b91506114d882611497565b602082019050919050565b600060208201905081810360008301526114fc816114c0565b9050919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601160045260246000fd5b600061153d82610e4e565b91507fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff820361156f5761156e611503565b5b600182019050919050565b60008190508160005260206000209050919050565b60006020601f8301049050919050565b600082821b905092915050565b6000600883026115dc7fffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff8261159f565b6115e6868361159f565b95508019841693508086168417925050509392505050565b6000819050919050565b600061162361161e61161984610e4e565b6115fe565b610e4e565b9050919050565b6000819050919050565b61163d83611608565b6116516116498261162a565b8484546115ac565b825550505050565b600090565b611666611659565b611671818484611634565b505050565b5b818110156116955761168a60008261165e565b600181019050611677565b5050565b601f8211156116da576116ab8161157a565b6116b48461158f565b810160208510156116c3578190505b6116d76116cf8561158f565b830182611676565b50505b505050565b600082821c905092915050565b60006116fd600019846008026116df565b1980831691505092915050565b600061171683836116ec565b9150826002028217905092915050565b61172f82610ec0565b67ffffffffffffffff81111561174857611747610ff2565b5b61175282546113fa565b61175d828285611699565b600060209050601f831160018114611790576000841561177e578287015190505b611788858261170a565b8655506117f0565b601f19841661179e8661157a565b60005b828110156117c6578489015182556001820191506020850194506020810190506117a1565b868310156117e357848901516117df601f8916826116ec565b8355505b6001600288020188555050505b505050505050565b600060608201905061180d6000830186610eb1565b818103602083015261181f8185610f17565b905061182e6040830184610eb1565b949350505050565b600061184182610e4e565b915061184c83610e4e565b925082820190508082111561186457611863611503565b5b92915050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052601260045260246000fd5b60006118a482610e4e565b91506118af83610e4e565b9250826118bf576118be61186a565b5b828204905092915050565b7f4e6f7420696e2077686974656c69737400000000000000000000000000000000600082015250565b6000611900601083610ecb565b915061190b826118ca565b602082019050919050565b6000602082019050818103600083015261192f816118f3565b9050919050565b7f50726f706f73616c20697320636c6f7365640000000000000000000000000000600082015250565b600061196c601283610ecb565b915061197782611936565b602082019050919050565b6000602082019050818103600083015261199b8161195f565b9050919050565b7f446561646c696e65206861732070617373656400000000000000000000000000600082015250565b60006119d8601383610ecb565b91506119e3826119a2565b602082019050919050565b60006020820190508181036000830152611a07816119cb565b9050919050565b7f416c726561647920766f746564206f6e20746869732070726f706f73616c0000600082015250565b6000611a44601e83610ecb565b9150611a4f82611a0e565b602082019050919050565b60006020820190508181036000830152611a7381611a37565b905091905056fea26469706673582212209fcb38fe5e37c8187e3dcbe8fdbbf75c909ad62011c72fcf4e9d313eee4778fb64736f6c63430008130033",
}

// VotingABI is the input ABI used to generate the binding from.
// Deprecated: Use VotingMetaData.ABI instead.
var VotingABI = VotingMetaData.ABI

// VotingBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use VotingMetaData.Bin instead.
var VotingBin = VotingMetaData.Bin

// DeployVoting deploys a new Ethereum contract, binding an instance of Voting to it.
func DeployVoting(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *Voting, error) {
	parsed, err := VotingMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(VotingBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &Voting{VotingCaller: VotingCaller{contract: contract}, VotingTransactor: VotingTransactor{contract: contract}, VotingFilterer: VotingFilterer{contract: contract}}, nil
}

// Voting is an auto generated Go binding around an Ethereum contract.
type Voting struct {
	VotingCaller     // Read-only binding to the contract
	VotingTransactor // Write-only binding to the contract
	VotingFilterer   // Log filterer for contract events
}

// VotingCaller is an auto generated read-only Go binding around an Ethereum contract.
type VotingCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VotingTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VotingFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VotingSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VotingSession struct {
	Contract     *Voting           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VotingCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VotingCallerSession struct {
	Contract *VotingCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// VotingTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VotingTransactorSession struct {
	Contract     *VotingTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// VotingRaw is an auto generated low-level Go binding around an Ethereum contract.
type VotingRaw struct {
	Contract *Voting // Generic contract binding to access the raw methods on
}

// VotingCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VotingCallerRaw struct {
	Contract *VotingCaller // Generic read-only contract binding to access the raw methods on
}

// VotingTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VotingTransactorRaw struct {
	Contract *VotingTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVoting creates a new instance of Voting, bound to a specific deployed contract.
func NewVoting(address common.Address, backend bind.ContractBackend) (*Voting, error) {
	contract, err := bindVoting(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Voting{VotingCaller: VotingCaller{contract: contract}, VotingTransactor: VotingTransactor{contract: contract}, VotingFilterer: VotingFilterer{contract: contract}}, nil
}

// NewVotingCaller creates a new read-only instance of Voting, bound to a specific deployed contract.
func NewVotingCaller(address common.Address, caller bind.ContractCaller) (*VotingCaller, error) {
	contract, err := bindVoting(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VotingCaller{contract: contract}, nil
}

// NewVotingTransactor creates a new write-only instance of Voting, bound to a specific deployed contract.
func NewVotingTransactor(address common.Address, transactor bind.ContractTransactor) (*VotingTransactor, error) {
	contract, err := bindVoting(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VotingTransactor{contract: contract}, nil
}

// NewVotingFilterer creates a new log filterer instance of Voting, bound to a specific deployed contract.
func NewVotingFilterer(address common.Address, filterer bind.ContractFilterer) (*VotingFilterer, error) {
	contract, err := bindVoting(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VotingFilterer{contract: contract}, nil
}

// bindVoting binds a generic wrapper to an already deployed contract.
func bindVoting(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VotingMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Voting *VotingRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Voting.Contract.VotingCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Voting *VotingRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voting.Contract.VotingTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Voting *VotingRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Voting.Contract.VotingTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Voting *VotingCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Voting.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Voting *VotingTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Voting.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Voting *VotingTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Voting.Contract.contract.Transact(opts, method, params...)
}

// Admin is a free data retrieval call binding the contract method 0xf851a440.
//
// Solidity: function admin() view returns(address)
func (_Voting *VotingCaller) Admin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Voting.contract.Call(opts, &out, "admin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Admin is a free data retrieval call binding the contract method 0xf851a440.
//
// Solidity: function admin() view returns(address)
func (_Voting *VotingSession) Admin() (common.Address, error) {
	return _Voting.Contract.Admin(&_Voting.CallOpts)
}

// Admin is a free data retrieval call binding the contract method 0xf851a440.
//
// Solidity: function admin() view returns(address)
func (_Voting *VotingCallerSession) Admin() (common.Address, error) {
	return _Voting.Contract.Admin(&_Voting.CallOpts)
}

// GetProposal is a free data retrieval call binding the contract method 0xc7f758a8.
//
// Solidity: function getProposal(uint256 _proposalId) view returns(uint256 id, string title, string description, uint256 deadlineTimestamp, uint256 yesVotes, uint256 noVotes, bool isClosed, bool isPassed)
func (_Voting *VotingCaller) GetProposal(opts *bind.CallOpts, _proposalId *big.Int) (struct {
	Id                *big.Int
	Title             string
	Description       string
	DeadlineTimestamp *big.Int
	YesVotes          *big.Int
	NoVotes           *big.Int
	IsClosed          bool
	IsPassed          bool
}, error) {
	var out []interface{}
	err := _Voting.contract.Call(opts, &out, "getProposal", _proposalId)

	outstruct := new(struct {
		Id                *big.Int
		Title             string
		Description       string
		DeadlineTimestamp *big.Int
		YesVotes          *big.Int
		NoVotes           *big.Int
		IsClosed          bool
		IsPassed          bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Id = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Title = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Description = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.DeadlineTimestamp = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.YesVotes = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.NoVotes = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.IsClosed = *abi.ConvertType(out[6], new(bool)).(*bool)
	outstruct.IsPassed = *abi.ConvertType(out[7], new(bool)).(*bool)

	return *outstruct, err

}

// GetProposal is a free data retrieval call binding the contract method 0xc7f758a8.
//
// Solidity: function getProposal(uint256 _proposalId) view returns(uint256 id, string title, string description, uint256 deadlineTimestamp, uint256 yesVotes, uint256 noVotes, bool isClosed, bool isPassed)
func (_Voting *VotingSession) GetProposal(_proposalId *big.Int) (struct {
	Id                *big.Int
	Title             string
	Description       string
	DeadlineTimestamp *big.Int
	YesVotes          *big.Int
	NoVotes           *big.Int
	IsClosed          bool
	IsPassed          bool
}, error) {
	return _Voting.Contract.GetProposal(&_Voting.CallOpts, _proposalId)
}

// GetProposal is a free data retrieval call binding the contract method 0xc7f758a8.
//
// Solidity: function getProposal(uint256 _proposalId) view returns(uint256 id, string title, string description, uint256 deadlineTimestamp, uint256 yesVotes, uint256 noVotes, bool isClosed, bool isPassed)
func (_Voting *VotingCallerSession) GetProposal(_proposalId *big.Int) (struct {
	Id                *big.Int
	Title             string
	Description       string
	DeadlineTimestamp *big.Int
	YesVotes          *big.Int
	NoVotes           *big.Int
	IsClosed          bool
	IsPassed          bool
}, error) {
	return _Voting.Contract.GetProposal(&_Voting.CallOpts, _proposalId)
}

// HasVoted is a free data retrieval call binding the contract method 0x43859632.
//
// Solidity: function hasVoted(uint256 , address ) view returns(bool)
func (_Voting *VotingCaller) HasVoted(opts *bind.CallOpts, arg0 *big.Int, arg1 common.Address) (bool, error) {
	var out []interface{}
	err := _Voting.contract.Call(opts, &out, "hasVoted", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasVoted is a free data retrieval call binding the contract method 0x43859632.
//
// Solidity: function hasVoted(uint256 , address ) view returns(bool)
func (_Voting *VotingSession) HasVoted(arg0 *big.Int, arg1 common.Address) (bool, error) {
	return _Voting.Contract.HasVoted(&_Voting.CallOpts, arg0, arg1)
}

// HasVoted is a free data retrieval call binding the contract method 0x43859632.
//
// Solidity: function hasVoted(uint256 , address ) view returns(bool)
func (_Voting *VotingCallerSession) HasVoted(arg0 *big.Int, arg1 common.Address) (bool, error) {
	return _Voting.Contract.HasVoted(&_Voting.CallOpts, arg0, arg1)
}

// ProposalCount is a free data retrieval call binding the contract method 0xda35c664.
//
// Solidity: function proposalCount() view returns(uint256)
func (_Voting *VotingCaller) ProposalCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Voting.contract.Call(opts, &out, "proposalCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProposalCount is a free data retrieval call binding the contract method 0xda35c664.
//
// Solidity: function proposalCount() view returns(uint256)
func (_Voting *VotingSession) ProposalCount() (*big.Int, error) {
	return _Voting.Contract.ProposalCount(&_Voting.CallOpts)
}

// ProposalCount is a free data retrieval call binding the contract method 0xda35c664.
//
// Solidity: function proposalCount() view returns(uint256)
func (_Voting *VotingCallerSession) ProposalCount() (*big.Int, error) {
	return _Voting.Contract.ProposalCount(&_Voting.CallOpts)
}

// Proposals is a free data retrieval call binding the contract method 0x013cf08b.
//
// Solidity: function proposals(uint256 ) view returns(uint256 id, string title, string description, uint256 deadlineTimestamp, uint256 yesVotes, uint256 noVotes, bool isClosed)
func (_Voting *VotingCaller) Proposals(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Id                *big.Int
	Title             string
	Description       string
	DeadlineTimestamp *big.Int
	YesVotes          *big.Int
	NoVotes           *big.Int
	IsClosed          bool
}, error) {
	var out []interface{}
	err := _Voting.contract.Call(opts, &out, "proposals", arg0)

	outstruct := new(struct {
		Id                *big.Int
		Title             string
		Description       string
		DeadlineTimestamp *big.Int
		YesVotes          *big.Int
		NoVotes           *big.Int
		IsClosed          bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Id = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Title = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Description = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.DeadlineTimestamp = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.YesVotes = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.NoVotes = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.IsClosed = *abi.ConvertType(out[6], new(bool)).(*bool)

	return *outstruct, err

}

// Proposals is a free data retrieval call binding the contract method 0x013cf08b.
//
// Solidity: function proposals(uint256 ) view returns(uint256 id, string title, string description, uint256 deadlineTimestamp, uint256 yesVotes, uint256 noVotes, bool isClosed)
func (_Voting *VotingSession) Proposals(arg0 *big.Int) (struct {
	Id                *big.Int
	Title             string
	Description       string
	DeadlineTimestamp *big.Int
	YesVotes          *big.Int
	NoVotes           *big.Int
	IsClosed          bool
}, error) {
	return _Voting.Contract.Proposals(&_Voting.CallOpts, arg0)
}

// Proposals is a free data retrieval call binding the contract method 0x013cf08b.
//
// Solidity: function proposals(uint256 ) view returns(uint256 id, string title, string description, uint256 deadlineTimestamp, uint256 yesVotes, uint256 noVotes, bool isClosed)
func (_Voting *VotingCallerSession) Proposals(arg0 *big.Int) (struct {
	Id                *big.Int
	Title             string
	Description       string
	DeadlineTimestamp *big.Int
	YesVotes          *big.Int
	NoVotes           *big.Int
	IsClosed          bool
}, error) {
	return _Voting.Contract.Proposals(&_Voting.CallOpts, arg0)
}

// VotersWhitelist is a free data retrieval call binding the contract method 0x4567d74c.
//
// Solidity: function votersWhitelist(address ) view returns(bool)
func (_Voting *VotingCaller) VotersWhitelist(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Voting.contract.Call(opts, &out, "votersWhitelist", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// VotersWhitelist is a free data retrieval call binding the contract method 0x4567d74c.
//
// Solidity: function votersWhitelist(address ) view returns(bool)
func (_Voting *VotingSession) VotersWhitelist(arg0 common.Address) (bool, error) {
	return _Voting.Contract.VotersWhitelist(&_Voting.CallOpts, arg0)
}

// VotersWhitelist is a free data retrieval call binding the contract method 0x4567d74c.
//
// Solidity: function votersWhitelist(address ) view returns(bool)
func (_Voting *VotingCallerSession) VotersWhitelist(arg0 common.Address) (bool, error) {
	return _Voting.Contract.VotersWhitelist(&_Voting.CallOpts, arg0)
}

// AddVoter is a paid mutator transaction binding the contract method 0xf4ab9adf.
//
// Solidity: function addVoter(address _voter) returns()
func (_Voting *VotingTransactor) AddVoter(opts *bind.TransactOpts, _voter common.Address) (*types.Transaction, error) {
	return _Voting.contract.Transact(opts, "addVoter", _voter)
}

// AddVoter is a paid mutator transaction binding the contract method 0xf4ab9adf.
//
// Solidity: function addVoter(address _voter) returns()
func (_Voting *VotingSession) AddVoter(_voter common.Address) (*types.Transaction, error) {
	return _Voting.Contract.AddVoter(&_Voting.TransactOpts, _voter)
}

// AddVoter is a paid mutator transaction binding the contract method 0xf4ab9adf.
//
// Solidity: function addVoter(address _voter) returns()
func (_Voting *VotingTransactorSession) AddVoter(_voter common.Address) (*types.Transaction, error) {
	return _Voting.Contract.AddVoter(&_Voting.TransactOpts, _voter)
}

// CloseProposal is a paid mutator transaction binding the contract method 0x0386a016.
//
// Solidity: function closeProposal(uint256 _proposalId) returns()
func (_Voting *VotingTransactor) CloseProposal(opts *bind.TransactOpts, _proposalId *big.Int) (*types.Transaction, error) {
	return _Voting.contract.Transact(opts, "closeProposal", _proposalId)
}

// CloseProposal is a paid mutator transaction binding the contract method 0x0386a016.
//
// Solidity: function closeProposal(uint256 _proposalId) returns()
func (_Voting *VotingSession) CloseProposal(_proposalId *big.Int) (*types.Transaction, error) {
	return _Voting.Contract.CloseProposal(&_Voting.TransactOpts, _proposalId)
}

// CloseProposal is a paid mutator transaction binding the contract method 0x0386a016.
//
// Solidity: function closeProposal(uint256 _proposalId) returns()
func (_Voting *VotingTransactorSession) CloseProposal(_proposalId *big.Int) (*types.Transaction, error) {
	return _Voting.Contract.CloseProposal(&_Voting.TransactOpts, _proposalId)
}

// CreateProposal is a paid mutator transaction binding the contract method 0x0ce0ebf4.
//
// Solidity: function createProposal(string _title, string _description, uint256 _deadlineTimestamp) returns()
func (_Voting *VotingTransactor) CreateProposal(opts *bind.TransactOpts, _title string, _description string, _deadlineTimestamp *big.Int) (*types.Transaction, error) {
	return _Voting.contract.Transact(opts, "createProposal", _title, _description, _deadlineTimestamp)
}

// CreateProposal is a paid mutator transaction binding the contract method 0x0ce0ebf4.
//
// Solidity: function createProposal(string _title, string _description, uint256 _deadlineTimestamp) returns()
func (_Voting *VotingSession) CreateProposal(_title string, _description string, _deadlineTimestamp *big.Int) (*types.Transaction, error) {
	return _Voting.Contract.CreateProposal(&_Voting.TransactOpts, _title, _description, _deadlineTimestamp)
}

// CreateProposal is a paid mutator transaction binding the contract method 0x0ce0ebf4.
//
// Solidity: function createProposal(string _title, string _description, uint256 _deadlineTimestamp) returns()
func (_Voting *VotingTransactorSession) CreateProposal(_title string, _description string, _deadlineTimestamp *big.Int) (*types.Transaction, error) {
	return _Voting.Contract.CreateProposal(&_Voting.TransactOpts, _title, _description, _deadlineTimestamp)
}

// RemoveVoter is a paid mutator transaction binding the contract method 0x86c1ff68.
//
// Solidity: function removeVoter(address _voter) returns()
func (_Voting *VotingTransactor) RemoveVoter(opts *bind.TransactOpts, _voter common.Address) (*types.Transaction, error) {
	return _Voting.contract.Transact(opts, "removeVoter", _voter)
}

// RemoveVoter is a paid mutator transaction binding the contract method 0x86c1ff68.
//
// Solidity: function removeVoter(address _voter) returns()
func (_Voting *VotingSession) RemoveVoter(_voter common.Address) (*types.Transaction, error) {
	return _Voting.Contract.RemoveVoter(&_Voting.TransactOpts, _voter)
}

// RemoveVoter is a paid mutator transaction binding the contract method 0x86c1ff68.
//
// Solidity: function removeVoter(address _voter) returns()
func (_Voting *VotingTransactorSession) RemoveVoter(_voter common.Address) (*types.Transaction, error) {
	return _Voting.Contract.RemoveVoter(&_Voting.TransactOpts, _voter)
}

// Vote is a paid mutator transaction binding the contract method 0xc9d27afe.
//
// Solidity: function vote(uint256 _proposalId, bool _support) returns()
func (_Voting *VotingTransactor) Vote(opts *bind.TransactOpts, _proposalId *big.Int, _support bool) (*types.Transaction, error) {
	return _Voting.contract.Transact(opts, "vote", _proposalId, _support)
}

// Vote is a paid mutator transaction binding the contract method 0xc9d27afe.
//
// Solidity: function vote(uint256 _proposalId, bool _support) returns()
func (_Voting *VotingSession) Vote(_proposalId *big.Int, _support bool) (*types.Transaction, error) {
	return _Voting.Contract.Vote(&_Voting.TransactOpts, _proposalId, _support)
}

// Vote is a paid mutator transaction binding the contract method 0xc9d27afe.
//
// Solidity: function vote(uint256 _proposalId, bool _support) returns()
func (_Voting *VotingTransactorSession) Vote(_proposalId *big.Int, _support bool) (*types.Transaction, error) {
	return _Voting.Contract.Vote(&_Voting.TransactOpts, _proposalId, _support)
}

// VotingProposalCreatedIterator is returned from FilterProposalCreated and is used to iterate over the raw logs and unpacked data for ProposalCreated events raised by the Voting contract.
type VotingProposalCreatedIterator struct {
	Event *VotingProposalCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingProposalCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingProposalCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingProposalCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingProposalCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingProposalCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingProposalCreated represents a ProposalCreated event raised by the Voting contract.
type VotingProposalCreated struct {
	Id                *big.Int
	Title             string
	DeadlineTimestamp *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterProposalCreated is a free log retrieval operation binding the contract event 0xf5dc0da9afa6d080780a49fd8c680f03d2ddf3c067cd6d0c85360c096644d2d3.
//
// Solidity: event ProposalCreated(uint256 id, string title, uint256 deadlineTimestamp)
func (_Voting *VotingFilterer) FilterProposalCreated(opts *bind.FilterOpts) (*VotingProposalCreatedIterator, error) {

	logs, sub, err := _Voting.contract.FilterLogs(opts, "ProposalCreated")
	if err != nil {
		return nil, err
	}
	return &VotingProposalCreatedIterator{contract: _Voting.contract, event: "ProposalCreated", logs: logs, sub: sub}, nil
}

// WatchProposalCreated is a free log subscription operation binding the contract event 0xf5dc0da9afa6d080780a49fd8c680f03d2ddf3c067cd6d0c85360c096644d2d3.
//
// Solidity: event ProposalCreated(uint256 id, string title, uint256 deadlineTimestamp)
func (_Voting *VotingFilterer) WatchProposalCreated(opts *bind.WatchOpts, sink chan<- *VotingProposalCreated) (event.Subscription, error) {

	logs, sub, err := _Voting.contract.WatchLogs(opts, "ProposalCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingProposalCreated)
				if err := _Voting.contract.UnpackLog(event, "ProposalCreated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProposalCreated is a log parse operation binding the contract event 0xf5dc0da9afa6d080780a49fd8c680f03d2ddf3c067cd6d0c85360c096644d2d3.
//
// Solidity: event ProposalCreated(uint256 id, string title, uint256 deadlineTimestamp)
func (_Voting *VotingFilterer) ParseProposalCreated(log types.Log) (*VotingProposalCreated, error) {
	event := new(VotingProposalCreated)
	if err := _Voting.contract.UnpackLog(event, "ProposalCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingVotedIterator is returned from FilterVoted and is used to iterate over the raw logs and unpacked data for Voted events raised by the Voting contract.
type VotingVotedIterator struct {
	Event *VotingVoted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingVotedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingVoted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingVoted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingVotedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingVotedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingVoted represents a Voted event raised by the Voting contract.
type VotingVoted struct {
	ProposalId *big.Int
	Voter      common.Address
	Support    bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterVoted is a free log retrieval operation binding the contract event 0xf2913dbe661ee2acc4a046d8fbcdc792373bda34c41c6086484b5345e5785e5f.
//
// Solidity: event Voted(uint256 indexed proposalId, address indexed voter, bool support)
func (_Voting *VotingFilterer) FilterVoted(opts *bind.FilterOpts, proposalId []*big.Int, voter []common.Address) (*VotingVotedIterator, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _Voting.contract.FilterLogs(opts, "Voted", proposalIdRule, voterRule)
	if err != nil {
		return nil, err
	}
	return &VotingVotedIterator{contract: _Voting.contract, event: "Voted", logs: logs, sub: sub}, nil
}

// WatchVoted is a free log subscription operation binding the contract event 0xf2913dbe661ee2acc4a046d8fbcdc792373bda34c41c6086484b5345e5785e5f.
//
// Solidity: event Voted(uint256 indexed proposalId, address indexed voter, bool support)
func (_Voting *VotingFilterer) WatchVoted(opts *bind.WatchOpts, sink chan<- *VotingVoted, proposalId []*big.Int, voter []common.Address) (event.Subscription, error) {

	var proposalIdRule []interface{}
	for _, proposalIdItem := range proposalId {
		proposalIdRule = append(proposalIdRule, proposalIdItem)
	}
	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _Voting.contract.WatchLogs(opts, "Voted", proposalIdRule, voterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingVoted)
				if err := _Voting.contract.UnpackLog(event, "Voted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVoted is a log parse operation binding the contract event 0xf2913dbe661ee2acc4a046d8fbcdc792373bda34c41c6086484b5345e5785e5f.
//
// Solidity: event Voted(uint256 indexed proposalId, address indexed voter, bool support)
func (_Voting *VotingFilterer) ParseVoted(log types.Log) (*VotingVoted, error) {
	event := new(VotingVoted)
	if err := _Voting.contract.UnpackLog(event, "Voted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingVoterAddedIterator is returned from FilterVoterAdded and is used to iterate over the raw logs and unpacked data for VoterAdded events raised by the Voting contract.
type VotingVoterAddedIterator struct {
	Event *VotingVoterAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingVoterAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingVoterAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingVoterAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingVoterAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingVoterAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingVoterAdded represents a VoterAdded event raised by the Voting contract.
type VotingVoterAdded struct {
	Voter common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterVoterAdded is a free log retrieval operation binding the contract event 0xa636f4a11e2d3ba7f89d042ecb0a6b886716e98cd49d8fd876ee0f73bced42b8.
//
// Solidity: event VoterAdded(address indexed voter)
func (_Voting *VotingFilterer) FilterVoterAdded(opts *bind.FilterOpts, voter []common.Address) (*VotingVoterAddedIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _Voting.contract.FilterLogs(opts, "VoterAdded", voterRule)
	if err != nil {
		return nil, err
	}
	return &VotingVoterAddedIterator{contract: _Voting.contract, event: "VoterAdded", logs: logs, sub: sub}, nil
}

// WatchVoterAdded is a free log subscription operation binding the contract event 0xa636f4a11e2d3ba7f89d042ecb0a6b886716e98cd49d8fd876ee0f73bced42b8.
//
// Solidity: event VoterAdded(address indexed voter)
func (_Voting *VotingFilterer) WatchVoterAdded(opts *bind.WatchOpts, sink chan<- *VotingVoterAdded, voter []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _Voting.contract.WatchLogs(opts, "VoterAdded", voterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingVoterAdded)
				if err := _Voting.contract.UnpackLog(event, "VoterAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVoterAdded is a log parse operation binding the contract event 0xa636f4a11e2d3ba7f89d042ecb0a6b886716e98cd49d8fd876ee0f73bced42b8.
//
// Solidity: event VoterAdded(address indexed voter)
func (_Voting *VotingFilterer) ParseVoterAdded(log types.Log) (*VotingVoterAdded, error) {
	event := new(VotingVoterAdded)
	if err := _Voting.contract.UnpackLog(event, "VoterAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VotingVoterRemovedIterator is returned from FilterVoterRemoved and is used to iterate over the raw logs and unpacked data for VoterRemoved events raised by the Voting contract.
type VotingVoterRemovedIterator struct {
	Event *VotingVoterRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *VotingVoterRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VotingVoterRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(VotingVoterRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *VotingVoterRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VotingVoterRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VotingVoterRemoved represents a VoterRemoved event raised by the Voting contract.
type VotingVoterRemoved struct {
	Voter common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterVoterRemoved is a free log retrieval operation binding the contract event 0xa14a79af012d1756818f9bd59ccfc9ad185a71df86b9392d9059d9e6faf6d644.
//
// Solidity: event VoterRemoved(address indexed voter)
func (_Voting *VotingFilterer) FilterVoterRemoved(opts *bind.FilterOpts, voter []common.Address) (*VotingVoterRemovedIterator, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _Voting.contract.FilterLogs(opts, "VoterRemoved", voterRule)
	if err != nil {
		return nil, err
	}
	return &VotingVoterRemovedIterator{contract: _Voting.contract, event: "VoterRemoved", logs: logs, sub: sub}, nil
}

// WatchVoterRemoved is a free log subscription operation binding the contract event 0xa14a79af012d1756818f9bd59ccfc9ad185a71df86b9392d9059d9e6faf6d644.
//
// Solidity: event VoterRemoved(address indexed voter)
func (_Voting *VotingFilterer) WatchVoterRemoved(opts *bind.WatchOpts, sink chan<- *VotingVoterRemoved, voter []common.Address) (event.Subscription, error) {

	var voterRule []interface{}
	for _, voterItem := range voter {
		voterRule = append(voterRule, voterItem)
	}

	logs, sub, err := _Voting.contract.WatchLogs(opts, "VoterRemoved", voterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VotingVoterRemoved)
				if err := _Voting.contract.UnpackLog(event, "VoterRemoved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseVoterRemoved is a log parse operation binding the contract event 0xa14a79af012d1756818f9bd59ccfc9ad185a71df86b9392d9059d9e6faf6d644.
//
// Solidity: event VoterRemoved(address indexed voter)
func (_Voting *VotingFilterer) ParseVoterRemoved(log types.Log) (*VotingVoterRemoved, error) {
	event := new(VotingVoterRemoved)
	if err := _Voting.contract.UnpackLog(event, "VoterRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
