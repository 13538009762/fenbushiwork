CREATE DATABASE IF NOT EXISTS `voting_db` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE `voting_db`;

-- Create proposal table
CREATE TABLE IF NOT EXISTS `proposal` (
    `id` BIGINT NOT NULL COMMENT 'Proposal ID from smart contract',
    `title` VARCHAR(255) NOT NULL COMMENT 'Proposal Title',
    `description` TEXT COMMENT 'Proposal Description',
    `deadline_block` BIGINT NOT NULL COMMENT 'Deadline block height',
    `yes_votes` BIGINT DEFAULT 0 COMMENT 'Number of YES votes',
    `no_votes` BIGINT DEFAULT 0 COMMENT 'Number of NO votes',
    `is_closed` TINYINT(1) DEFAULT 0 COMMENT 'Is voting closed (0: false, 1: true)',
    `create_time` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT 'Creation Time',
    `update_time` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT 'Update Time',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Proposal Table';

-- Create voter whitelist table (optional, primarily stored on-chain, but useful for quick query)
CREATE TABLE IF NOT EXISTS `voter_whitelist` (
    `address` VARCHAR(42) NOT NULL COMMENT 'Voter Ethereum Address',
    `is_active` TINYINT(1) DEFAULT 1 COMMENT 'Is active (1: active, 0: inactive)',
    `create_time` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT 'Creation Time',
    PRIMARY KEY (`address`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Voter Whitelist Table';
