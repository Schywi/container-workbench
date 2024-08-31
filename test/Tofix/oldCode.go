
// The Helm commands below are running in the current terminal and not inside the cluster or container."
func lintAndBuildHelmChartD(name, chartPath string,valuesPath string) (bytes.Buffer,error){
   //  valuesPath string
    // This could be removed; you could use the lint package from helm instead.
    lintCmd := exec.Command("helm", "lint", chartPath)
    lintOutput, err := lintCmd.CombinedOutput()
    fmt.Sprintf("helm lint output:\n%s", lintOutput)
    if err != nil {
        return bytes.Buffer{},fmt.Errorf("helm lint failed: %s\nOutput: %s", err, lintOutput)
    }
   
    // Run helm template command
    // Argocd chart need to have the env values updated first
    // "-f", valuesPath
    var helmOutput bytes.Buffer
    if name == "argocd"{
        helmOutput, err = runCommand("helm", []string{"template", chartPath , "-f", valuesPath,"--include-crds"}, nil)
        if err != nil {
            return bytes.Buffer{},fmt.Errorf("Failed to run helm template: %v\nOutput: %s", err, helmOutput.String())
        }
    }
	helmOutput, err = runCommand("helm", []string{"template", chartPath,"--include-crds"}, nil)
	if err != nil {
		return bytes.Buffer{},fmt.Errorf("Failed to run helm template: %v\nOutput: %s", err, helmOutput.String())
	}

    return helmOutput, nil
}

// Create a temporary directory and file to store the generated valid Helm template
func renderHelmTemplateD(t *testing.T, name string) (string,string) {
    // the string should be checked what if it's a wrong one?
     dir, err := os.MkdirTemp("","helm-manifests")
     if err != nil {
        fmt.Println("Temp dir name err", err)
     }
 
     var valuesPath string
     if name == "argocd"{
         values := createTemplate()
         envs := getEnvs()
         valuesPath,err := insertHelmValues(values, envs,dir)
         fmt.Println("valuesPath", valuesPath)
         if err != nil {t.Fatal(err)}
     }
 
     helmChartPath, err :=  filepath.Abs(baseChartPath + name)
     if err != nil {
           t.Fatal(err)
     }
     path := filepath.Join(dir, name+".yaml")
     output,err := lintAndBuildHelmChart(name, helmChartPath,valuesPath)
     if err != nil {t.Fatal(err)}
     err = os.WriteFile(path, output.Bytes(), os.ModeTemporary)
     if err != nil {t.Fatal(err)}
 
     //  err = validateHelmChart(path)
       //if err != nil {t.Fatal(err)}
      
       return path, dir
 }