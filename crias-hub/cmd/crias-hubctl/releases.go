package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ViniciusLopes7/Crias-Server/crias-hub/internal/hubversion"
)

type releaseInfo struct {
	Tag               string `json:"tag_name"`
	Prerelease, Draft bool
	Assets            []struct{ Name string }
}

var releaseTag = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,95}$`)

func availableReleases(data []byte) ([]option, error) {
	var releases []releaseInfo
	if err := json.Unmarshal(data, &releases); err != nil {
		return nil, err
	}
	var choices []option
	for _, r := range releases {
		if r.Draft || !releaseTag.MatchString(r.Tag) {
			continue
		}
		files := map[string]bool{}
		for _, a := range r.Assets {
			files[a.Name] = true
		}
		if !files["hub-native.zip"] || !files["SOURCE_COMMIT"] || !files["SHA256SUMS"] {
			continue
		}
		kind := "Estável"
		if r.Prerelease {
			kind = "Pré-release"
		}
		choices = append(choices, option{r.Tag, r.Tag + "  •  " + kind, "Conferir origem e baixar o pacote oficial"})
	}
	if len(choices) == 0 {
		return nil, errors.New("nenhuma publicação compatível com o Hub nativo")
	}
	return choices, nil
}

func verifiedRelease(manifest, source, raw []byte) (string, error) {
	rev := strings.TrimSpace(string(source))
	if !commitRE.MatchString(rev) {
		return "", errors.New("revisão inválida")
	}
	hashes := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(manifest)), "\n") {
		hash, name, ok := strings.Cut(l, "  ")
		if !ok || !shaRE.MatchString(hash) || hashes[name] != "" {
			return "", errors.New("manifesto de integridade inválido")
		}
		hashes[name] = hash
	}
	if hashes["hub-native.zip"] != sum(raw) || hashes["SOURCE_COMMIT"] != sum(source) {
		return "", errors.New("SHA-256 do pacote ou da origem divergente")
	}
	pair, err := readNative(raw)
	if err != nil {
		return "", err
	}
	actual, err := pair.revision()
	if err != nil || actual != rev {
		return "", errors.New("revisão dos binários divergente")
	}
	return rev, nil
}

func releaseMenu(root string, ask func(string) string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	data, err := fetch(ctx, "https://api.github.com/repos/"+project+"/releases?per_page=30", 8<<20)
	if err != nil {
		return err
	}
	options, err := availableReleases(data)
	if err != nil {
		return err
	}
	current := hubversion.String("hub")
	tag := pick("Versões oficiais", current, options, ask)
	if tag == "" {
		return nil
	}
	valid := false
	for _, o := range options {
		if o.key == tag {
			valid = true
		}
	}
	if !valid {
		return errors.New("selecione uma versão listada")
	}
	base := "https://github.com/" + project + "/releases/download/" + tag + "/"
	sums, err := fetch(ctx, base+"SHA256SUMS", 64<<10)
	if err != nil {
		return err
	}
	source, err := fetch(ctx, base+"SOURCE_COMMIT", 256)
	if err != nil {
		return err
	}
	fmt.Println("Baixando", tag)
	raw, err := fetch(ctx, base+"hub-native.zip", maxAsset)
	if err != nil {
		return err
	}
	rev, err := verifiedRelease(sums, source, raw)
	if err != nil {
		return err
	}
	if strings.HasSuffix(current, " "+rev) {
		return present("Hub", "Esta revisão já está ativa.")
	}
	if reviewInput(ask, fmt.Sprintf("Atual %s\nDestino %s • %s\nSHA-256 %s\nA escolha pode instalar uma versão anterior. Feche outras sessões e confira a compatibilidade do catálogo.\n", current, tag, rev, sum(raw)), "Digite atualizar para substituir os binários locais") != "atualizar" {
		return nil
	}
	if err = imageTransaction("native-update", root, ".crias-native", "native", true, func(dir string) error { return assembleNative(dir, raw) }); err != nil {
		return err
	}
	fmt.Println("Para atualizar o controlador do sistema, reabra o Hub e escolha 8 → Preparar controlador administrativo.")
	return errReload
}
