package main_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo"
	. "github.com/onsi/gomega"

	"github.com/onsi/gomega/gexec"
)

var _ = Describe("Main", func() {
	var tmpDir, repositoryDir string

	runCLI := func(stdin string) []string {
		command := exec.Command(cli)
		command.Stdin = bytes.NewBufferString(stdin)

		stdout := &bytes.Buffer{}

		session, err := gexec.Start(command, stdout, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())

		session.Wait(time.Minute)
		Expect(session.ExitCode()).To(Equal(0))

		var result []map[string]string

		err = json.Unmarshal(stdout.Bytes(), &result)
		Expect(err).NotTo(HaveOccurred())

		versions := []string{}
		for _, version := range result {
			versions = append(versions, version["version"])
		}

		return versions
	}

	request := func(version string) string {
		if version == "" {
			return fmt.Sprintf(`{"source":{"uri":"file://%s"}}`, repositoryDir)
		}

		return fmt.Sprintf(`{"source":{"uri":"file://%s"},"version":{"version":"%s"}}`, repositoryDir, version)
	}

	BeforeEach(func() {
		var err error

		tmpDir, err = ioutil.TempDir("", "metalink-repository-resource-check")
		Expect(err).NotTo(HaveOccurred())

		repositoryDir = filepath.Join(tmpDir, "repository")
		Expect(os.MkdirAll(repositoryDir, 0700)).To(Succeed())

		// written out of order, and 1.10 and 1.100 sort before 1.9 as strings
		for _, version := range []string{"1.10", "1.9", "1.100", "1.11"} {
			meta4 := fmt.Sprintf(`<metalink xmlns="urn:ietf:params:xml:ns:metalink">
  <file name="stemcell-%s.tgz">
    <size>1</size>
    <version>%s</version>
  </file>
</metalink>`, version, version)

			err = ioutil.WriteFile(filepath.Join(repositoryDir, fmt.Sprintf("v%s.meta4", version)), []byte(meta4), 0600)
			Expect(err).NotTo(HaveOccurred())
		}
	})

	AfterEach(func() {
		os.RemoveAll(tmpDir)
	})

	It("returns only the latest version without a current version", func() {
		Expect(runCLI(request(""))).To(Equal([]string{"1.100"}))
	})

	It("returns nothing when the current version is the latest", func() {
		Expect(runCLI(request("1.100"))).To(BeEmpty())
	})

	It("returns a single newer version", func() {
		Expect(runCLI(request("1.11"))).To(Equal([]string{"1.100"}))
	})

	It("returns several newer versions oldest first", func() {
		Expect(runCLI(request("1.9"))).To(Equal([]string{"1.10", "1.11", "1.100"}))
	})
})
