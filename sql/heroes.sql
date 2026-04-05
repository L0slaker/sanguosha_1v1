CREATE TABLE IF NOT EXISTS heroes (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(64) NOT NULL,
    faction VARCHAR(16) NOT NULL,
    max_hp INT NOT NULL,
    skills VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

INSERT INTO heroes (id, name, faction, max_hp, skills, description) VALUES
    ('caocao', CONVERT(0xe69bb9e6938d USING utf8mb4), 'wei', 4, CONVERT(0xe5a5b8e99b84e38081e68aa4e9a9be USING utf8mb4), CONVERT(0xe5a5b8e99b84efbc9ae5bd93e4bda0e58f97e588b0e4bca4e5aeb3e5908eefbc8ce4bda0e58fafe4bba5e88eb7e5be97e980a0e68890e6ada4e4bca4e5aeb3e79a84e7898ce38082e68aa4e9a9beefbc9ae4b8bbe585ace68a80efbc8ce585b6e4bb96e9ad8fe58abfe58a9be8a792e889b2e58fafe4bba5e4b8bae4bda0e68993e587bae4b880e5bca0e38090e997aae38091e38082 USING utf8mb4)),
    ('guanyu', CONVERT(0xe585b3e7bebd USING utf8mb4), 'shu', 4, CONVERT(0xe6ada6e59ca3 USING utf8mb4), CONVERT(0xe6ada6e59ca3efbc9ae587bae7898ce998b6e6aeb5efbc8ce4bda0e58fafe4bba5e5b086e7baa2e889b2e7898ce5bd93e38090e69d80e38091e4bdbfe794a8e68896e68993e587bae38082 USING utf8mb4)),
    ('guojia', CONVERT(0xe983ade59889 USING utf8mb4), 'wei', 3, CONVERT(0xe98197e8aea1 USING utf8mb4), CONVERT(0xe98197e8aea1efbc9ae5bd93e4bda0e58f97e588b031e782b9e4bca4e5aeb3e5908eefbc8ce4bda0e58fafe4bba5e691b8e4b8a4e5bca0e7898cefbc8ce784b6e5908ee4bda0e58fafe4bba5e5b086e887b3e5a49ae4b8a4e5bca0e6898be7898ce4baa4e7bb99e585b6e4bb96e8a792e889b2e38082 USING utf8mb4)),
    ('huangyueying', CONVERT(0xe9bb84e69c88e88bb1 USING utf8mb4), 'shu', 3, CONVERT(0xe99b86e699bae38081e5a587e6898d USING utf8mb4), CONVERT(0xe99b86e699baefbc9ae5bd93e4bda0e4bdbfe794a8e4b880e5bca0e994a6e59b8ae7898ce697b6efbc8ce4bda0e58fafe4bba5e691b8e4b880e5bca0e7898ce38082e5a587e6898defbc9ae99481e5ae9ae68a80efbc8ce4bda0e4bdbfe794a8e994a6e59b8ae7898ce697a0e8b79de7a6bbe99990e588b6e38082 USING utf8mb4)),
    ('liubei', CONVERT(0xe58898e5a487 USING utf8mb4), 'shu', 4, CONVERT(0xe4bb81e5beb7 USING utf8mb4), CONVERT(0xe4bb81e5beb7efbc9ae587bae7898ce998b6e6aeb5efbc8ce4bda0e58fafe4bba5e5b086e4bbbbe6848fe5bca0e6898be7898ce4baa4e7bb99e585b6e4bb96e8a792e889b2efbc8ce784b6e5908ee4bda0e4ba8ee6ada4e998b6e6aeb5e58685e7bb99e587bae7acace4ba8ce5bca0e6898be7898ce697b6efbc8ce4bda0e59b9ee5a48d31e782b9e4bd93e58a9be38082 USING utf8mb4)),
    ('machao', CONVERT(0xe9a9ace8b685 USING utf8mb4), 'shu', 4, CONVERT(0xe99381e9aa91 USING utf8mb4), CONVERT(0xe99381e9aa91efbc9ae5bd93e4bda0e4bdbfe794a8e38090e69d80e38091e68c87e5ae9ae4b880e5908de79baee6a087e8a792e889b2e5908eefbc8ce4bda0e58fafe4bba5e8bf9be8a18ce588a4e5ae9aefbc8ce88ba5e7bb93e69e9ce4b8bae7baa2e889b2efbc8ce6ada4e38090e69d80e38091e4b88de58fafe8a2abe38090e997aae38091e5938de5ba94e38082 USING utf8mb4)),
    ('simayi', CONVERT(0xe58fb8e9a9ace687bf USING utf8mb4), 'wei', 3, CONVERT(0xe58f8de9a688e38081e9acbce6898d USING utf8mb4), CONVERT(0xe58f8de9a688efbc9ae5bd93e4bda0e58f97e588b0e4bca4e5aeb3e5908eefbc8ce4bda0e58fafe4bba5e88eb7e5be97e4bca4e5aeb3e69da5e6ba90e79a84e4b880e5bca0e7898ce38082e9acbce6898defbc9ae5bd93e4b880e5908de8a792e889b2e79a84e588a4e5ae9ae7898ce7949fe69588e5898defbc8ce4bda0e58fafe4bba5e68993e587bae4b880e5bca0e6898be7898ce4bba3e69bbfe4b98be38082 USING utf8mb4)),
    ('sunquan', CONVERT(0xe5ad99e69d83 USING utf8mb4), 'wu', 4, CONVERT(0xe588b6e8a1a1 USING utf8mb4), CONVERT(0xe588b6e8a1a1efbc9ae587bae7898ce998b6e6aeb5e99990e4b880e6aca1efbc8ce4bda0e58fafe4bba5e5bc83e7bdaee4bbbbe6848fe5bca0e7898cefbc8ce784b6e5908ee691b8e7ad89e9878fe79a84e7898ce38082 USING utf8mb4)),
    ('zhangfei', CONVERT(0xe5bca0e9a39e USING utf8mb4), 'shu', 4, CONVERT(0xe59286e593ae USING utf8mb4), CONVERT(0xe59286e593aeefbc9ae587bae7898ce998b6e6aeb5e58685efbc8ce4bda0e58fafe4bba5e4bdbfe794a8e4bbbbe6848fe5bca0e38090e69d80e38091e38082 USING utf8mb4)),
    ('zhaoyun', CONVERT(0xe8b5b5e4ba91 USING utf8mb4), 'shu', 4, CONVERT(0xe9be99e88386 USING utf8mb4), CONVERT(0xe9be99e88386efbc9ae4bda0e58fafe4bba5e5b086e38090e69d80e38091e5bd93e38090e997aae38091e38081e38090e997aae38091e5bd93e38090e69d80e38091e4bdbfe794a8e68896e68993e587bae38082 USING utf8mb4)),
    ('zhenji', CONVERT(0xe79484e5a7ac USING utf8mb4), 'wei', 3, CONVERT(0xe580bee59bbde38081e6b49be7a59e USING utf8mb4), CONVERT(0xe580bee59bbdefbc9ae4bda0e58fafe4bba5e5b086e4b880e5bca0e9bb91e889b2e6898be7898ce5bd93e38090e997aae38091e4bdbfe794a8e68896e68993e587bae38082e6b49be7a59eefbc9ae58786e5a487e998b6e6aeb5efbc8ce4bda0e58fafe4bba5e8bf9be8a18ce588a4e5ae9aefbc8ce88ba5e7bb93e69e9ce4b8bae9bb91e889b2efbc8ce4bda0e88eb7e5be97e6ada4e7898ce5b9b6e58fafe4bba5e7bba7e7bbade588a4e5ae9ae38082 USING utf8mb4)),
    ('zhugeliang', CONVERT(0xe8afb8e8919be4baae USING utf8mb4), 'shu', 3, CONVERT(0xe8a782e6989fe38081e7a9bae59f8e USING utf8mb4), CONVERT(0xe8a782e6989fefbc9ae58786e5a487e998b6e6aeb5efbc8ce4bda0e58fafe4bba5e8a782e79c8be7898ce5a086e9a1b658e5bca0e7898cefbc8858e4b8bae5ad98e6b4bbe8a792e889b2e695b0e4b894e69c80e5a49a35efbc89efbc8ce784b6e5908ee4bbbbe6848fe8b083e695b4e9a1bae5ba8fe38082e7a9bae59f8eefbc9ae99481e5ae9ae68a80efbc8ce88ba5e4bda0e6b2a1e69c89e6898be7898cefbc8ce4bda0e4b88de883bde68890e4b8bae38090e69d80e38091e68896e38090e586b3e69697e38091e79a84e79baee6a087e38082 USING utf8mb4))
ON DUPLICATE KEY UPDATE
    name = VALUES(name),
    faction = VALUES(faction),
    max_hp = VALUES(max_hp),
    skills = VALUES(skills),
    description = VALUES(description);
