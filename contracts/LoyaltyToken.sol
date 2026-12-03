// SPDX-License-Identifier: UNLICENSED
pragma solidity 0.8.39;

import {ERC20} from "@openzeppelin/contracts/token/ERC20/ERC20.sol";

contract LoyaltyToken is ERC20 {
    address public immutable program;

    error OnlyProgram();
    error NonTransferable();

    constructor() ERC20("Loyalty Token", "LT") {
        program = msg.sender;
    }

    modifier onlyProgram() {
        if (msg.sender != program) revert OnlyProgram();
        _;
    }

    function decimals() public pure override returns (uint8) {
        return 0;
    }

    function approve(address, uint256) public pure override returns (bool) {
        revert NonTransferable();
    }

    function transfer(address, uint256) public pure override returns (bool) {
        revert NonTransferable();
    }

    function transferFrom(address, address, uint256) public pure override returns (bool) {
        revert NonTransferable();
    }

    function mint(address customer, uint256 amount) external onlyProgram {
        _mint(customer, amount);
    }

    function burn(address customer, uint256 amount) external onlyProgram {
        _burn(customer, amount);
    }
}
