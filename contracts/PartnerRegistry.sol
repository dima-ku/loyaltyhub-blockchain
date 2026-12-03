// SPDX-License-Identifier: UNLICENSED
pragma solidity 0.8.39;

import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {Ownable2Step} from "@openzeppelin/contracts/access/Ownable2Step.sol";

contract PartnerRegistry is Ownable2Step {
    struct Partner {
        address signer;
        bool active;
    }

    error InvalidPartnerId();
    error UnknownPartner(bytes32 partnerId);
    error PartnerAlreadyExists(bytes32 partnerId);
    error InvalidSigner();
    error SignerAlreadyRegistered(address signer);
    error InactivePartnerSigner(address signer);

    event PartnerAdded(bytes32 indexed partnerId, address indexed signer);
    event PartnerStatusChanged(bytes32 indexed partnerId, bool active);
    event PartnerSignerChanged(bytes32 indexed partnerId, address indexed oldSigner, address indexed newSigner);

    mapping(bytes32 partnerId => Partner partner) public partners;
    mapping(address signer => bytes32 partnerId) public partnerIdBySigner;

    constructor(address admin) Ownable(admin) {}

    function addPartner(bytes32 partnerId, address signer) external onlyOwner {
        if (partnerId == bytes32(0)) revert InvalidPartnerId();
        if (partners[partnerId].signer != address(0)) revert PartnerAlreadyExists(partnerId);
        _requireAvailableSigner(signer);

        partners[partnerId] = Partner(signer, true);
        partnerIdBySigner[signer] = partnerId;
        emit PartnerAdded(partnerId, signer);
    }

    function setPartnerActive(bytes32 partnerId, bool active) external onlyOwner {
        Partner storage partner = partners[partnerId];
        if (partner.signer == address(0)) revert UnknownPartner(partnerId);
        partner.active = active;
        emit PartnerStatusChanged(partnerId, active);
    }

    function setPartnerSigner(bytes32 partnerId, address signer) external onlyOwner {
        Partner storage partner = partners[partnerId];
        address oldSigner = partner.signer;
        if (oldSigner == address(0)) revert UnknownPartner(partnerId);
        _requireAvailableSigner(signer);

        delete partnerIdBySigner[oldSigner];
        partnerIdBySigner[signer] = partnerId;
        partner.signer = signer;
        emit PartnerSignerChanged(partnerId, oldSigner, signer);
    }

    function requireActivePartner(address signer) external view returns (bytes32 partnerId) {
        partnerId = partnerIdBySigner[signer];
        if (!partners[partnerId].active) revert InactivePartnerSigner(signer);
    }

    function _requireAvailableSigner(address signer) private view {
        if (signer == address(0)) revert InvalidSigner();
        if (partnerIdBySigner[signer] != bytes32(0)) revert SignerAlreadyRegistered(signer);
    }
}
