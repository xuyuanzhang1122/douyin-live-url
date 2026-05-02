package douyinresolver

import "testing"

func TestExtractURLFromDouyinShareText(t *testing.T) {
	input := "5- #在抖音，记录美好生活#【岁岁咹_Luv】正在直播，来和我一起支持Ta吧。复制下方链接，打开【抖音】，直接观看直播！ https://v.douyin.com/jx6bkISCEAc/ 5@7.com :9pm"
	got, ok := ExtractURL(input)
	if !ok {
		t.Fatal("expected URL")
	}
	want := "https://v.douyin.com/jx6bkISCEAc/"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExtractURLRejectsNonDouyinURL(t *testing.T) {
	_, ok := ExtractURL("watch https://example.com/live")
	if ok {
		t.Fatal("expected non-douyin URL to be rejected")
	}
}
