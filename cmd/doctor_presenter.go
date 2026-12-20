package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/fatih/color"
	im "github.com/lejeunel/vignette/entities/image"
	dr "github.com/lejeunel/vignette/use-cases/doctor"
)

var (
	green = color.New(color.FgGreen).SprintFunc()
	red   = color.New(color.FgRed).SprintFunc()
)

type DoctorCLIPresenter struct {
	NumImagesChecked   int
	NumMissingImages   int
	lastCheck          time.Time
	missingLogPath     string
	missingLog         *os.File
	exams              []dr.Exam
	doneImageIntegrity bool
}

func NewDoctorCLIPresenter(missingLogPath string) *DoctorCLIPresenter {
	p := &DoctorCLIPresenter{missingLogPath: missingLogPath}
	return p
}

func (p *DoctorCLIPresenter) logMissingImage(id im.ImageId) {
	if p.missingLog == nil {
		file, err := os.Create(p.missingLogPath)
		if err != nil {
			panic(fmt.Errorf("open file to store missing image IDs: %w", err))
		}
		p.missingLog = file
	}
	_, err := fmt.Fprintln(p.missingLog, id)
	if err != nil {
		panic(fmt.Errorf("writing missing image id to file: %w", err))
	}
}

func (p *DoctorCLIPresenter) closeMissingLog() {
	if p.missingLog == nil {
		return
	}
	if err := p.missingLog.Close(); err != nil {
		panic(fmt.Errorf("closing missing image id file: %w", err))
	}
}

func (p *DoctorCLIPresenter) PresentExam(exam dr.Exam) {
	p.exams = append(p.exams, exam)
	p.printExam(exam)
}

func (p *DoctorCLIPresenter) printExam(r dr.Exam) {
	if r.Error == nil {
		fmt.Printf("%s: %s\n", green("OK"), r.Description)
	} else {
		fmt.Printf("%s: %s: %v\n", red("ERROR"), r.Description, r.Error)
	}
}

func (p *DoctorCLIPresenter) SuccessCheckImageIntegrity(id im.ImageId) {
	p.lastCheck = time.Now()
	p.NumImagesChecked += 1
	rate := 1 / time.Since(p.lastCheck).Seconds()
	fmt.Printf("Raw images: %d checked, %d missing [%.2f it/sec]\n",
		p.NumImagesChecked, p.NumMissingImages, rate)
}

func (p *DoctorCLIPresenter) ErrorCheckImageIntegrity(id im.ImageId) {
	p.lastCheck = time.Now()
	p.NumImagesChecked += 1
	p.NumMissingImages += 1
	p.logMissingImage(id)
}

func (p *DoctorCLIPresenter) DoneCheckImageIntegrity() {
	p.doneImageIntegrity = true
	p.closeMissingLog()
	exam := dr.Exam{Description: "Checking raw image store integrity"}

	if p.NumMissingImages > 0 {
		exam.Error = fmt.Errorf(
			"Remote store is missing %d images out of %v",
			p.NumMissingImages,
			p.NumImagesChecked,
		)
	}
	p.exams = append(p.exams, exam)
}

func (p *DoctorCLIPresenter) numErrors() int {
	numErr := 0
	for _, e := range p.exams {
		if e.Error != nil {
			numErr += 1
		}
	}
	return numErr
}

func (p *DoctorCLIPresenter) numExams() int {
	if p.doneImageIntegrity {
		return len(p.exams) + 1
	}
	return len(p.exams)
}

func (p *DoctorCLIPresenter) Summarize() {
	fmt.Printf("Performed %v exams and got %v error(s)\n", p.numExams(), p.numErrors())
	for _, e := range p.exams {
		if e.Error != nil {
			p.printExam(e)
		}
	}
}
