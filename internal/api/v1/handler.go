package v1

import (
	"encoding/json"
	"net/http"

	"github.com/jaychillin2607/raft_key_value/internal/api/types"
	"github.com/jaychillin2607/raft_key_value/internal/middleware/logger"
	"github.com/jaychillin2607/raft_key_value/internal/store"
	"go.uber.org/zap"
)

var KVStore store.KVStore

func init() {
	Logger = logger.GetLogger()
	s, err := store.NewKVStore()
	if err != nil {
		Logger.Panic("key value store initialization error:", zap.Error(err))
	}
	KVStore = s
}

func Get(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	decoder.DisallowUnknownFields()

	var getBody types.GetRequest
	err := decoder.Decode(&getBody)
	if err != nil {
		Logger.Error("json decoding err:", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	value, err := KVStore.Get(r.Context(), getBody.Key)
	if err != nil {
		Logger.Error("could not get key, err:", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var resp types.GetResponse
	resp.Key = getBody.Key
	resp.Value = value
	w.WriteHeader(http.StatusOK)
	w.Header().Set("content-type", "application/json")
	respData, err := json.Marshal(&resp)
	if err != nil {
		Logger.Error("could not encode key-value pair, err:", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Write(respData)
}

func Set(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	decoder.DisallowUnknownFields()

	var setBody types.SetRequest
	err := decoder.Decode(&setBody)
	if err != nil {
		Logger.Error("json decoding err:", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	err = KVStore.Set(r.Context(), setBody.Key, setBody.Value)
	if err != nil {
		Logger.Error("could not set key-value, err :", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func Delete(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	defer r.Body.Close()
	decoder.DisallowUnknownFields()

	var deleteBody types.DeleteRequest
	err := decoder.Decode(&deleteBody)
	if err != nil {
		Logger.Error("json decoding err:", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	err = KVStore.Delete(r.Context(), deleteBody.Key)
	if err != nil {
		Logger.Error("could not delete key, err :", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
func Size(w http.ResponseWriter, r *http.Request) {

	size, err := KVStore.Size(r.Context())
	if err != nil {
		Logger.Error("could not get key-value store size, err :", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	var resp types.SizeResponse
	resp.Size = size
	w.WriteHeader(http.StatusOK)
	w.Header().Set("content-type", "application/json")
	respData, err := json.Marshal(&resp)
	if err != nil {
		Logger.Error("could not encode size, err:", zap.Error(err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Write(respData)
}
