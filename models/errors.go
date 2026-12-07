package models

import "errors"

var ErrNotFound = errors.New("cette fuite n'existe pas")
var ErrBadRequest = errors.New("paramètre invalide")
var ErrTimeout = errors.New("l'API ne répond pas à temps")
var ErrUnavailable = errors.New("le service est momentanément indisponible")
