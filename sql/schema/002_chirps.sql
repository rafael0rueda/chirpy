-- +goose Up
CREATE TABLE chirps (
   id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
   created_at TIMESTAMP NOT NULL,
   updated_at TIMESTAMP NOT NULL,
   body VARCHAR(255) NOT NULL,
   user_id UUID NOT NULL,
   FOREIGN KEY(user_id) REFERENCES users(id) 
);

-- +goose Down
DROP TABLE chirps;
