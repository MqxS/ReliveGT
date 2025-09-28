package api

import (
	"PhotoNotes/src/datastore"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func randomFilename(ext string) (string, error) {
	bytes := make([]byte, 16) // 128-bit random
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes) + ext, nil
}

func DeviceUpload(w http.ResponseWriter, r *http.Request) {
	userIDStr := mux.Vars(r)["id"]
	userID, err := bson.ObjectIDFromHex(userIDStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	user, err := datastore.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	err = r.ParseMultipartForm(100 << 20) // 100 MB max
	if err != nil {
		http.Error(w, "Could not parse multipart form", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File not provided", http.StatusBadRequest)
		return
	}

	saveDir := "C:\\Users\\Max\\GolandProjects\\PhotoNotes\\uploads"
	err = os.MkdirAll(saveDir, os.ModePerm)
	if err != nil {
		http.Error(w, "Could not create upload directory", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(handler.Filename)
	randomName, err := randomFilename(ext)
	if err != nil {
		http.Error(w, "Could not generate filename", http.StatusInternalServerError)
		return
	}
	savePath := filepath.Join(saveDir, randomName)

	outFile, err := os.Create(savePath)
	if err != nil {
		http.Error(w, "Could not save file", http.StatusInternalServerError)
		return
	}

	_, err = io.Copy(outFile, file)
	if err != nil {
		http.Error(w, "Failed to write file", http.StatusInternalServerError)
		return
	}

	err = outFile.Close()
	if err != nil {
		log.Error().Err(err).Msg("Failed to close output file")
	}

	err = file.Close()
	if err != nil {
		log.Error().Err(err).Msg("Failed to close file")
	}

	cmd := exec.Command(
		"python",
		"ai.py",
		savePath,
		user.ID.Hex(),
		"--delete",
	)

	cmd.Dir = "C:\\Users\\Max\\PycharmProjects\\hackgt-ai-agent"

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		http.Error(w, fmt.Sprintf("Python script failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
