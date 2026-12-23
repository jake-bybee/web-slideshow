package faces

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const EmbeddingSize = 512

type Match struct {
	PersonID  string  `json:"personId"`
	Name      string  `json:"name"`
	BirthDate *string `json:"birthDate"`
	Distance  float64 `json:"distance"`
}

type Searcher interface {
	Search(ctx context.Context, embedding []float32) ([]Match, error)
}

type Store struct {
	pool        *pgxpool.Pool
	maxDistance float64
	limit       int
}

func Connect(ctx context.Context, databaseURL string, maxDistance float64, limit int) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool, maxDistance: maxDistance, limit: limit}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func Normalize(values []float64) ([]float32, error) {
	if len(values) != EmbeddingSize {
		return nil, fmt.Errorf("embedding must contain %d numbers", EmbeddingSize)
	}
	var sum float64
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("embedding must contain finite numbers")
		}
		sum += value * value
	}
	if sum == 0 {
		return nil, fmt.Errorf("embedding must not be all zeros")
	}
	scale := 1 / math.Sqrt(sum)
	out := make([]float32, EmbeddingSize)
	for i, value := range values {
		out[i] = float32(value * scale)
	}
	return out, nil
}

func VectorLiteral(values []float32) string {
	var builder strings.Builder
	builder.Grow(len(values) * 8)
	builder.WriteByte('[')
	for i, value := range values {
		if i > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(strconv.FormatFloat(float64(value), 'g', 9, 32))
	}
	builder.WriteByte(']')
	return builder.String()
}

func (s *Store) Search(ctx context.Context, embedding []float32) ([]Match, error) {
	if len(embedding) != EmbeddingSize {
		return nil, fmt.Errorf("embedding must contain %d numbers", EmbeddingSize)
	}
	const query = `
SELECT person_id, name, birth_date, distance
FROM (
  SELECT DISTINCT ON (asset_face."personGroupId")
    asset_face."personGroupId"::text AS person_id,
    COALESCE(person.name, '') AS name,
    to_char(person."birthDate", 'YYYY-MM-DD') AS birth_date,
    (face_search.embedding <=> $1::halfvec) AS distance
  FROM asset_face
  JOIN face_search ON face_search."faceId" = asset_face.id
  LEFT JOIN person ON person."personGroupId" = asset_face."personGroupId"
  WHERE asset_face."deletedAt" IS NULL
    AND asset_face."assetDeletedAt" IS NULL
    AND asset_face."personGroupId" IS NOT NULL
  ORDER BY asset_face."personGroupId",
           (face_search.embedding <=> $1::halfvec),
           (COALESCE(person.name, '') = '')
) matches
WHERE distance <= $2
ORDER BY distance
LIMIT $3`
	rows, err := s.pool.Query(ctx, query, VectorLiteral(embedding), s.maxDistance, s.limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	matches := []Match{}
	for rows.Next() {
		var match Match
		if err := rows.Scan(&match.PersonID, &match.Name, &match.BirthDate, &match.Distance); err != nil {
			return nil, err
		}
		matches = append(matches, match)
	}
	return matches, rows.Err()
}
