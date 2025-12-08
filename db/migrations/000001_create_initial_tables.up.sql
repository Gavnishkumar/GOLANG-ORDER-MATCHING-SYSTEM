CREATE TABLE `orders` (
                          `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
                          `symbol` VARCHAR(20) NOT NULL,
                          `side` ENUM('buy', 'sell') NOT NULL,
                          `type` ENUM('limit', 'market') NOT NULL,
                          `status` ENUM('open', 'partially_filled', 'filled', 'canceled') NOT NULL,
                          `price` DECIMAL(20, 8) NULL,
                          `quantity` DECIMAL(20, 8) NOT NULL,
                          `remaining_quantity` DECIMAL(20, 8) NOT NULL,
                          `created_at` TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
                          `updated_at` TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),

                          PRIMARY KEY (`id`),
                          INDEX `idx_symbol_status` (`symbol`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;


CREATE TABLE `trades` (
                          `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
                          `symbol` VARCHAR(20) NOT NULL,
                          `buy_order_id` BIGINT UNSIGNED NOT NULL,
                          `sell_order_id` BIGINT UNSIGNED NOT NULL,
                          `price` DECIMAL(20, 8) NOT NULL,
                          `quantity` DECIMAL(20, 8) NOT NULL,
                          `executed_at` TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),

                          PRIMARY KEY (`id`),
                          INDEX `idx_symbol_executed_at` (`symbol`, `executed_at` DESC),

                          CONSTRAINT `fk_trades_buy_order_id` FOREIGN KEY (`buy_order_id`) REFERENCES `orders` (`id`),
                          CONSTRAINT `fk_trades_sell_order_id` FOREIGN KEY (`sell_order_id`) REFERENCES `orders` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;